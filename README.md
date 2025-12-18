Pet Adoption API
A backend-only REST API built in Go (Golang) for managing pet adoption workflows.
The system supports user authentication, role-based access control, shelters, pets, and adoption requests, including asynchronous background processing.
Tech Stack
Language: Go
Framework: Gin
Database: PostgreSQL
ORM: GORM
Authentication: JWT
Logging: Zap (structured logging)
Metrics: Prometheus
Containerization: Docker & Docker Compose
Project Roles
Our team follows an industry-like structure:
Team Lead – architecture decisions, code reviews
Scrum Master – task planning and coordination
Core Backend Developer – API and business logic
QA Engineer – testing, validation, and quality assurance
Domain Model
Main Entities
User
Roles: admin, user, shelter
Shelter
Owned by a user
Contains multiple pets
Pet
Belongs to a shelter
Can be adopted once
AdoptionRequest
Created by users for pets
Approved/rejected by shelter owners or admins
Relationships
User → Shelters (one-to-many)
Shelter → Pets (one-to-many)
User → AdoptionRequests (one-to-many)
Pet → AdoptionRequests (one-to-many)
Authentication & Authorization
JWT-based authentication
Passwords are stored as hashed values
Role-based access control enforced via middleware
Roles
Role	Permissions
Admin	Full access
Shelter	Manage adoption requests for owned pets
User	Browse pets and apply for adoption
API Endpoints
Authentication
POST   /auth/register   → Register user
POST   /auth/login      → Login user (JWT issued)
Pets
GET    /pets/           → Get all pets
GET    /pets/:id        → Get pet by ID
POST   /pets/           → Create pet (admin)
PUT    /pets/:id        → Update pet (admin)
DELETE /pets/:id        → Delete pet (admin)
Shelters
GET    /shelters/       → Get all shelters
GET    /shelters/:id    → Get shelter by ID
POST   /shelters/       → Create shelter (admin)
PUT    /shelters/:id    → Update shelter (admin)
DELETE /shelters/:id    → Delete shelter (admin)
Adoptions
POST   /adoptions/:petID/apply   → Apply for adoption (user)
GET    /adoptions/my             → User's adoption requests
GET    /adoptions/shelter        → Shelter adoption requests
PATCH  /adoptions/:id/approve    → Approve adoption (shelter/admin)
PATCH  /adoptions/:id/reject     → Reject adoption (shelter/admin)
Background Processing
Adoption events are processed asynchronously using:
Goroutines
Buffered channels
Graceful shutdown implemented via context.Context
Middleware
JWT Authentication
Role-based Authorization
Request Logging (structured logs)
CORS
Rate Limiting
Metrics Collection
Observability
Logging
Structured JSON logs using Zap
Request-level logging middleware
Metrics
Prometheus metrics exposed at:
GET /metrics
Includes:
Request count
Request duration
Reliability Features
Retry with exponential backoff for critical DB writes
Idempotent adoption requests (same user + pet)
Graceful shutdown
Safe async event handling
Running the Project
With Docker
docker compose up --build
API will be available at:
http://localhost:8081
Environment Variables
SERVER_PORT=8081
JWT_SECRET=your_secret_key
DB_URL=postgres://user:password@localhost:5434/pet_adoption
CORS_ORIGINS=http://localhost:4200
Testing
The API can be tested using:
Postman
cURL
Any HTTP client
Project Type Compliance
Backend-only REST API
JSON over HTTP
No frontend or templating
Go-based architecture
Real-world business domain
Conclusion
This project demonstrates:
Clean Go backend architecture
Secure authentication and authorization
Concurrency and background processing
Observability and reliability patterns
Industry-style team collaboration