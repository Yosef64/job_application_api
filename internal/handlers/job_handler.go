package handlers

import (
	"net/http"
	"strconv"

	"job-application-api/internal/repository"
	"job-application-api/internal/services"
	"job-application-api/internal/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type JobHandler struct {
	jobService services.JobService
}

func NewJobHandler(jobService services.JobService) *JobHandler {
	return &JobHandler{
		jobService: jobService,
	}
}

// CreateJob handles job creation (company users only)
func (h *JobHandler) CreateJob(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewUnauthorizedResponse("User not authenticated"))
		return
	}

	userIDObj, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid user ID", []string{err.Error()}))
		return
	}

	var req services.CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewValidationErrorResponse([]string{err.Error()}))
		return
	}

	job, err := h.jobService.CreateJob(c.Request.Context(), userIDObj, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusCreated, utils.NewSuccessResponse("Job created successfully", job))
}

// UpdateJob handles job updates (owner only)
func (h *JobHandler) UpdateJob(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewUnauthorizedResponse("User not authenticated"))
		return
	}

	userIDObj, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid user ID", []string{err.Error()}))
		return
	}

	jobID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid job ID", []string{err.Error()}))
		return
	}

	var req services.UpdateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewValidationErrorResponse([]string{err.Error()}))
		return
	}

	job, err := h.jobService.UpdateJob(c.Request.Context(), userIDObj, jobID, req)
	if err != nil {
		if err.Error() == "job not found" {
			c.JSON(http.StatusNotFound, utils.NewNotFoundResponse("Job"))
			return
		}
		if err.Error() == "unauthorized: you can only update your own jobs" {
			c.JSON(http.StatusForbidden, utils.NewForbiddenResponse(err.Error()))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, utils.NewSuccessResponse("Job updated successfully", job))
}

// DeleteJob handles job deletion (owner only)
func (h *JobHandler) DeleteJob(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewUnauthorizedResponse("User not authenticated"))
		return
	}

	userIDObj, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid user ID", []string{err.Error()}))
		return
	}

	jobID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid job ID", []string{err.Error()}))
		return
	}

	err = h.jobService.DeleteJob(c.Request.Context(), userIDObj, jobID)
	if err != nil {
		if err.Error() == "job not found" {
			c.JSON(http.StatusNotFound, utils.NewNotFoundResponse("Job"))
			return
		}
		if err.Error() == "unauthorized: you can only delete your own jobs" {
			c.JSON(http.StatusForbidden, utils.NewForbiddenResponse(err.Error()))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, utils.NewSuccessResponse("Job deleted successfully", nil))
}

// BrowseJobs handles job browsing with filters
func (h *JobHandler) BrowseJobs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	title := c.Query("title")
	location := c.Query("location")
	company := c.Query("company")

	pagination := utils.PaginationRequest{
		Page: page,
		Size: size,
	}

	filter := repository.JobBrowseFilter{
		Title:    title,
		Location: location,
		Company:  company,
	}

	response, err := h.jobService.BrowseJobs(c.Request.Context(), pagination, filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetJobByID handles getting job details
func (h *JobHandler) GetJobByID(c *gin.Context) {
	jobID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid job ID", []string{err.Error()}))
		return
	}

	job, err := h.jobService.GetJobByID(c.Request.Context(), jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.NewNotFoundResponse("Job"))
		return
	}

	c.JSON(http.StatusOK, utils.NewSuccessResponse("Job retrieved successfully", job))
}

// GetMyJobs handles getting company's own jobs
func (h *JobHandler) GetMyJobs(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.NewUnauthorizedResponse("User not authenticated"))
		return
	}

	userIDObj, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid user ID", []string{err.Error()}))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status := c.Query("status")

	pagination := utils.PaginationRequest{
		Page: page,
		Size: size,
	}

	filter := repository.JobFilter{
		Status: status,
	}

	response, err := h.jobService.GetJobsByCompany(c.Request.Context(), userIDObj, pagination, filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, response)
} 