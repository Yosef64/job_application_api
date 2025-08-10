# Job Application API

A RESTful API for a job application platform built with Go and the Gin framework. The system enables companies to post and manage job listings while allowing applicants to browse jobs, submit applications, and track their application status.

## Features

- User registration and authentication with email verification
- Role-based access control (Company/Applicant)
- Job posting and management
- Job application system with file upload
- Email notifications
- Rate limiting and security middleware
- MongoDB integration
- Comprehensive testing suite

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: MongoDB
- **Authentication**: JWT
- **File Storage**: Cloudinary
- **Email**: SMTP
- **Containerization**: Docker

## Project Structure

```
job-application-api/
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── handlers/        # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Data models
│   ├── repository/      # Data access layer
│   ├── services/        # Business logic layer
│   └── utils/           # Utility functions
├── migrations/          # Database migrations
├── docs/               # API documentation
├── tests/              # Test files
├── docker-compose.yml  # Docker compose configuration
├── Dockerfile          # Docker configuration
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- MongoDB
- Docker (optional)

### Environment Variables

Create a `.env` file in the root directory:

```env
PORT=8080
ENV=development
MONGO_URI=mongodb://localhost:27017
DATABASE_NAME=job_application_db
JWT_SECRET=your-secret-key
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
FROM_EMAIL=noreply@jobapp.com
CLOUDINARY_CLOUD_NAME=your-cloud-name
CLOUDINARY_API_KEY=your-api-key
CLOUDINARY_API_SECRET=your-api-secret
RATE_LIMIT_PER_MINUTE=60
```

### Running with Docker

```bash
docker-compose up --build
```

### Running Locally

1. Install dependencies:

```bash
go mod download
```

2. Run the application:

```bash
go run cmd/server/main.go
```

## API Documentation

The API documentation will be available at `/docs` once implemented with Swagger.

## Testing

Run tests with:

```bash
go test ./...
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.
