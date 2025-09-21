# Secure File Vault - Production-Grade Application

A comprehensive file vault system with advanced deduplication, sharing capabilities, and admin management features built for the BalkanID Full Stack Engineering Intern Capstone Task.

## 🚀 Features

### Core Features
- **File Deduplication**: SHA-256 based duplicate detection with storage savings tracking
- **Multi-File Upload**: Drag-and-drop interface with progress bars and MIME validation
- **File Management**: Complete CRUD operations with folder organization
- **Advanced Search**: Filter by name, type, size, date, tags, and uploader
- **File Sharing**: Public/private modes with download counters
- **Rate Limiting**: Configurable API limits (default: 2 calls/sec per user)
- **Storage Quotas**: Per-user limits (default: 10MB, admin: 100GB)
- **File Previews**: Support for images, PDFs, videos, and documents

### Security Features
- JWT-based authentication with bcrypt password hashing
- RBAC (Role-Based Access Control)
- Input validation and MIME type verification
- Rate limiting and storage quotas
- Comprehensive audit logging

### Admin Features
- User management with role assignment
- System analytics with charts and graphs
- File management across all users
- Audit log monitoring
- Storage statistics and optimization insights

## 🏗️ Tech Stack

- **Backend**: Go 1.21 with GraphQL (gqlgen)
- **Frontend**: React 18 with TypeScript
- **Database**: PostgreSQL 15
- **Cache**: Redis 7 (for rate limiting)
- **Containerization**: Docker Compose
- **UI**: Tailwind CSS with custom components
- **Charts**: Recharts for analytics visualization

## 📋 Quick Start

1. **Clone and Setup**
   ```bash
   git clone <repository-url>
   cd secure-file-vault
   cp .env.example .env
   ```

2. **Start with Docker**
   ```bash
   docker-compose up --build
   ```

3. **Access the Application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - GraphQL Playground: http://localhost:8080/playground

4. **Default Credentials**
   - Admin: admin@filevault.com / admin123
   - User: user@filevault.com / user123

## 🔧 Development

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for local development)

### Local Development
```bash
# Backend
cd backend
go mod download
go run cmd/server/main.go

# Frontend
npm install
npm run dev
```

### Environment Variables
See `.env.example` for all configuration options including:
- Database connection settings
- JWT secrets
- File upload limits
- Rate limiting configuration
- Admin user credentials

## 📊 Architecture

### Backend Architecture
- **GraphQL API**: Type-safe API with gqlgen
- **Service Layer**: Business logic separation
- **Middleware**: Authentication, rate limiting, logging
- **Database**: PostgreSQL with optimized schema
- **File Storage**: Local filesystem with deduplication

### Frontend Architecture
- **React + TypeScript**: Type-safe component development
- **Apollo Client**: GraphQL state management
- **Tailwind CSS**: Utility-first styling
- **Component Library**: Reusable UI components

### Database Schema
- **Users**: Authentication and profile management
- **Files**: File metadata with deduplication references
- **FileHashes**: Content-based deduplication storage
- **AuditLogs**: Comprehensive activity tracking
- **Folders**: Hierarchical file organization

## 🧪 Testing

### Automated Testing
```bash
# Backend tests
cd backend && go test ./...

# Frontend tests
npm test

# E2E tests with Playwright
npm run test:e2e
```

### UAT Checklist
- [ ] User registration and authentication
- [ ] File upload with deduplication
- [ ] File sharing and permissions
- [ ] Search and filtering functionality
- [ ] Admin panel operations
- [ ] Rate limiting enforcement
- [ ] Storage quota management

## 📈 Performance Features

- **File Deduplication**: Significant storage savings through SHA-256 hashing
- **Database Optimization**: Proper indexing and query optimization
- **Rate Limiting**: Redis-based request throttling
- **Efficient File Serving**: Streaming downloads with proper headers
- **Responsive UI**: Optimized for all device sizes

## 🔒 Security

- **Authentication**: JWT tokens with secure storage
- **Authorization**: Role-based access control
- **Input Validation**: Comprehensive server-side validation
- **File Security**: MIME type verification and content validation
- **Audit Logging**: Complete activity tracking
- **Rate Limiting**: Protection against abuse

## 📚 Documentation

- [Setup Instructions](docs/SETUP.md)
- [API Documentation](docs/API.md)
- [Database Schema](docs/DATABASE.md)
- [Architecture Overview](docs/ARCHITECTURE.md)

## 🚀 Deployment

### Docker Production
```bash
docker-compose -f docker-compose.prod.yml up -d
```

### Cloud Deployment
Ready for deployment on:
- AWS (ECS, RDS, S3)
- Google Cloud (GKE, Cloud SQL, Cloud Storage)
- Azure (AKS, PostgreSQL, Blob Storage)

## 📝 License

This project is part of the BalkanID Full Stack Engineering Intern Capstone Task.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📞 Support

For questions or issues, please refer to the documentation or create an issue in the repository.