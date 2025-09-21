# Architecture Overview

## System Architecture

The FileVault application follows a modern three-tier architecture with clear separation of concerns and microservices principles.

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│                 │    │                 │    │                 │
│   Frontend      │    │   Backend       │    │   Database      │
│   React + TS    │────│   Go + GraphQL  │────│   PostgreSQL    │
│                 │    │                 │    │                 │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │              ┌─────────────────┐              │
         │              │                 │              │
         └──────────────│   File Storage  │──────────────┘
                        │   Local/Cloud   │
                        │                 │
                        └─────────────────┘
```

## Component Overview

### Frontend Layer
- **Framework**: React 18 with TypeScript
- **State Management**: Apollo Client (GraphQL) + React Context
- **UI Framework**: Tailwind CSS with custom components
- **Build Tool**: Vite for fast development and optimized builds

### Backend Layer  
- **Language**: Go 1.21
- **API Layer**: GraphQL with gqlgen
- **Authentication**: JWT tokens with bcrypt password hashing
- **Database**: PostgreSQL with sql driver
- **Caching**: Redis for rate limiting and sessions
- **File Storage**: Local filesystem with configurable paths

### Infrastructure Layer
- **Containerization**: Docker with multi-stage builds
- **Orchestration**: Docker Compose for development
- **Database**: PostgreSQL 15 with connection pooling
- **Reverse Proxy**: Nginx for production deployments
- **Monitoring**: Health checks and structured logging

## Design Principles

### 1. Separation of Concerns
- Clear boundaries between presentation, business logic, and data layers
- Domain-driven design with service-oriented architecture
- Single responsibility principle applied to all components

### 2. Security First
- JWT-based authentication with secure token handling
- RBAC (Role-Based Access Control) for authorization
- Input validation and sanitization at all layers
- SQL injection prevention with parameterized queries
- CORS configuration for cross-origin security

### 3. Scalability
- Stateless backend services for horizontal scaling
- Database connection pooling and query optimization
- File deduplication to reduce storage requirements
- Configurable rate limiting and quotas

### 4. Performance
- GraphQL for efficient data fetching
- Database indexing strategy for fast queries
- File streaming for large uploads/downloads
- Client-side caching with Apollo Client

### 5. Maintainability
- Clean code principles with comprehensive documentation
- Modular architecture with clear interfaces
- Comprehensive error handling and logging
- Automated testing at all levels

## Data Flow

### File Upload Process
```
1. User selects files in React frontend
2. Frontend validates file types and sizes
3. Files sent to Go backend via multipart form
4. Backend calculates SHA-256 hash
5. Check PostgreSQL for existing hash
6. If duplicate: increment reference count
7. If new: store file and create hash record
8. Update user storage quota
9. Return success response to frontend
10. Frontend refreshes file list via GraphQL
```

### Authentication Flow
```
1. User submits credentials via GraphQL mutation
2. Backend validates against PostgreSQL users table
3. Bcrypt verification of password hash
4. Generate JWT token with user claims
5. Return token to frontend
6. Frontend stores token in localStorage
7. Token included in Authorization header for subsequent requests
8. Backend middleware validates token on protected routes
```

### File Access Control
```
1. User requests file access
2. Backend checks file ownership or sharing settings
3. For public files: allow access
4. For private files: verify ownership
5. For shared files: check file_shares table
6. Admin users: bypass ownership checks
7. Log access attempt in audit_logs
8. Serve file if authorized, deny if not
```

## Security Architecture

### Authentication & Authorization
- **JWT Tokens**: Stateless authentication with configurable expiration
- **Password Security**: Bcrypt hashing with salt
- **Role-Based Access**: User and admin roles with different permissions
- **Session Management**: Token refresh and secure logout

### Data Protection
- **Input Validation**: Comprehensive validation on all inputs
- **SQL Injection Prevention**: Parameterized queries throughout
- **XSS Protection**: Content Security Policy and output encoding
- **CSRF Protection**: SameSite cookies and token validation

### File Security
- **Upload Validation**: MIME type verification and size limits
- **Path Traversal Prevention**: Sanitized file paths
- **Virus Scanning**: Ready for integration with antivirus solutions
- **Access Logging**: Complete audit trail of file operations

## Scalability Considerations

### Horizontal Scaling
- Stateless backend design enables load balancing
- Database connection pooling for concurrent access
- File storage can be migrated to object storage (S3, etc.)
- Redis clustering for distributed rate limiting

### Vertical Scaling
- Efficient database queries with proper indexing
- Streaming file uploads/downloads for memory efficiency
- Connection pooling to handle more concurrent users
- Optimized GraphQL resolvers to prevent N+1 queries

### Performance Optimization
- Database query optimization with EXPLAIN analysis
- CDN integration for static asset delivery  
- File compression and deduplication
- Caching strategies at multiple layers

## Data Architecture

### Database Design
- **Normalized Schema**: Efficient storage with minimal redundancy
- **Foreign Key Constraints**: Data integrity and referential consistency
- **Indexing Strategy**: Optimized for common query patterns
- **Audit Logging**: Comprehensive activity tracking

### File Deduplication
- **SHA-256 Hashing**: Content-based deduplication
- **Reference Counting**: Track file usage across users
- **Storage Optimization**: Significant space savings for duplicate content
- **Integrity Checks**: Verify hash accuracy and reference counts

### Backup and Recovery
- **Database Backups**: Automated PostgreSQL dumps
- **File Backups**: Configurable backup strategies
- **Point-in-Time Recovery**: Transaction log replay capability
- **Disaster Recovery**: Multi-region deployment ready

## Monitoring and Observability

### Logging
- **Structured Logging**: JSON format for easy parsing
- **Log Levels**: Configurable verbosity (DEBUG, INFO, WARN, ERROR)
- **Audit Trails**: Complete activity logging for compliance
- **Error Tracking**: Comprehensive error reporting and alerting

### Metrics
- **Application Metrics**: Response times, throughput, error rates
- **Business Metrics**: Storage usage, file counts, user activity
- **Infrastructure Metrics**: Database performance, disk usage, memory
- **Security Metrics**: Authentication attempts, access violations

### Health Checks
- **Endpoint Health**: HTTP health check endpoints
- **Database Health**: Connection and query validation
- **Storage Health**: Disk space and file system checks
- **Dependency Health**: External service availability

## Development and Deployment

### Development Workflow
- **Local Development**: Docker Compose for consistent environments
- **Hot Reloading**: Vite for frontend, Go with air for backend
- **Database Migrations**: Version-controlled schema changes
- **Testing**: Unit, integration, and end-to-end testing

### Deployment Strategy
- **Containerization**: Docker images for all components
- **Infrastructure as Code**: Docker Compose configurations
- **Environment Management**: Environment-specific configurations
- **CI/CD Ready**: Prepared for automated deployment pipelines

### Quality Assurance
- **Code Quality**: Linting, formatting, and static analysis
- **Testing Strategy**: Comprehensive test coverage
- **Security Scanning**: Vulnerability assessment
- **Performance Testing**: Load testing and optimization

## Technology Stack Details

### Frontend Stack
```
React 18          - UI framework
TypeScript        - Type safety
Apollo Client     - GraphQL client
Tailwind CSS      - Utility-first styling
Vite             - Build tool
React Router      - Client-side routing
React Dropzone    - File upload UI
```

### Backend Stack
```
Go 1.21          - Backend language
gqlgen           - GraphQL code generation
Gin              - HTTP web framework
JWT-Go           - JSON Web Token implementation
bcrypt           - Password hashing
lib/pq           - PostgreSQL driver
go-redis         - Redis client
```

### Infrastructure Stack
```
PostgreSQL 15    - Primary database
Redis 7          - Caching and rate limiting
Docker           - Containerization
Docker Compose   - Multi-container orchestration
Nginx            - Reverse proxy and static serving
```

This architecture provides a solid foundation for a production-ready file vault application with security, scalability, and maintainability as core principles.