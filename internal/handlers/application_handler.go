package handlers

import (
	"net/http"
	"strconv"

	"job-application-api/internal/models"
	"job-application-api/internal/repository"
	"job-application-api/internal/services"
	"job-application-api/internal/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ApplicationHandler struct {
	appService services.ApplicationService
}

func NewApplicationHandler(appService services.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{
		appService: appService,
	}
}

// ApplyForJob handles job application submission (applicant only)
func (h *ApplicationHandler) ApplyForJob(c *gin.Context) {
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

	var req services.ApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewValidationErrorResponse([]string{err.Error()}))
		return
	}

	// TODO: Handle file upload for resume
	// file, err := c.FormFile("resume")
	// if err != nil {
	//     c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Resume file is required", []string{err.Error()}))
	//     return
	// }

	application, err := h.appService.ApplyForJob(c.Request.Context(), userIDObj, jobID, req)
	if err != nil {
		if err.Error() == "only applicants can apply for jobs" {
			c.JSON(http.StatusForbidden, utils.NewForbiddenResponse(err.Error()))
			return
		}
		if err.Error() == "can only apply to open jobs" {
			c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
			return
		}
		if err.Error() == "you have already applied for this job" {
			c.JSON(http.StatusConflict, utils.NewConflictResponse(err.Error()))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusCreated, utils.NewSuccessResponse("Job application submitted successfully", application))
}

// GetMyApplications handles getting user's applications (applicant only)
func (h *ApplicationHandler) GetMyApplications(c *gin.Context) {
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

	filter := repository.ApplicationFilter{
		Status: status,
	}

	response, err := h.appService.GetUserApplications(c.Request.Context(), userIDObj, pagination, filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetJobApplications handles getting applications for a job (company only)
func (h *ApplicationHandler) GetJobApplications(c *gin.Context) {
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

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status := c.Query("status")

	pagination := utils.PaginationRequest{
		Page: page,
		Size: size,
	}

	filter := repository.ApplicationStatusFilter{
		Status: status,
	}

	response, err := h.appService.GetJobApplications(c.Request.Context(), userIDObj, jobID, pagination, filter)
	if err != nil {
		if err.Error() == "only companies can view job applications" {
			c.JSON(http.StatusForbidden, utils.NewForbiddenResponse(err.Error()))
			return
		}
		if err.Error() == "unauthorized: you can only view applications for your own jobs" {
			c.JSON(http.StatusForbidden, utils.NewForbiddenResponse(err.Error()))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, response)
}

// UpdateApplicationStatus handles updating application status (company only)
func (h *ApplicationHandler) UpdateApplicationStatus(c *gin.Context) {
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

	applicationID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Invalid application ID", []string{err.Error()}))
		return
	}

	var req struct {
		Status string `json:"status" binding:"required,oneof=applied reviewed interview rejected hired"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewValidationErrorResponse([]string{err.Error()}))
		return
	}

	status := models.ApplicationStatus(req.Status)

	application, err := h.appService.UpdateApplicationStatus(c.Request.Context(), userIDObj, applicationID, status)
	if err != nil {
		if err.Error() == "application not found" {
			c.JSON(http.StatusNotFound, utils.NewNotFoundResponse("Application"))
			return
		}
		if err.Error() == "only companies can update application status" {
			c.JSON(http.StatusForbidden, utils.NewForbiddenResponse(err.Error()))
			return
		}
		if err.Error() == "unauthorized: you can only update applications for your own jobs" {
			c.JSON(http.StatusForbidden, utils.NewForbiddenResponse(err.Error()))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, utils.NewSuccessResponse("Application status updated successfully", application))
} 