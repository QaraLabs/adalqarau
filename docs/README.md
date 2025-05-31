# DACA API Documentation

Welcome to the DACA API documentation! This directory contains comprehensive documentation for all aspects of the DACA Project API system.

## 📚 Documentation Structure

### Core Documentation

- **[Architecture Overview](./architecture.md)** - System architecture, design patterns, and technology stack
- **[API Reference](./api-reference.md)** - Complete gRPC and REST API documentation
- **[Development Guide](./development.md)** - Setting up development environment and workflows
- **[Deployment Guide](./deployment.md)** - Production deployment instructions and configuration

### Service Documentation

- **[Authentication Service](./services/auth-service.md)** - User authentication and authorization
- **[Contract Diff Service](./services/contract-diff-service.md)** - Contract comparison and analysis
- **[Customer-Supplier Pairs](./services/customer-supplier-pair-service.md)** - Business relationship management
- **[Dumping Contracts Service](./services/dumping-contracts-service.md)** - Anti-dumping detection and analysis
- **[Problematic Contracts Service](./services/problematic-contracts-service.md)** - Contract issue identification
- **[Unload Excel Service](./services/unload-excel-service.md)** - Data export and Excel generation functionality

### Technical Documentation

- **[Database Schema](./database.md)** - Database design and migration management
- **[Configuration Reference](./configuration.md)** - Complete configuration options
- **[Monitoring & Logging](./monitoring.md)** - Observability and debugging
- **[Testing Guide](./testing.md)** - Testing strategies and best practices
- **[Troubleshooting](./troubleshooting.md)** - Common issues and solutions

## 🚀 Quick Start

1. **For Developers**: Start with [Development Guide](./development.md)
2. **For API Consumers**: See [API Reference](./api-reference.md)
3. **For DevOps**: Check [Deployment Guide](./deployment.md)
4. **For System Design**: Review [Architecture Overview](./architecture.md)

## 📖 About DACA Project

The DACA (Data Analysis for Contract Audit) API is a comprehensive backend system designed for managing and analyzing contract-related data. It provides tools for detecting problematic contracts, analyzing dumping practices, managing customer-supplier relationships, and generating detailed reports.

### Key Features

- **Contract Analysis**: Advanced algorithms for detecting contract anomalies
- **Data Export**: Flexible Excel export functionality with customizable filters
- **User Management**: Role-based access control with regional permissions
- **Real-time Processing**: Background jobs for continuous data processing
- **RESTful & gRPC APIs**: Dual API support for different integration needs

### Technology Stack

- **Backend**: Go (Golang) with gRPC and HTTP/REST
- **Database**: PostgreSQL with migration management
- **Storage**: S3-compatible object storage (MinIO)
- **Authentication**: JWT-based authentication with role-based access
- **API Gateway**: gRPC-Gateway for HTTP/REST translation
- **Documentation**: OpenAPI/Swagger specifications

## 🤝 Contributing

When contributing to the project, please:

1. Read the [Development Guide](./development.md) for setup instructions
2. Follow the coding standards outlined in the documentation
3. Update relevant documentation for any changes
4. Ensure all tests pass before submitting changes

## 📞 Support

For technical questions or issues:

1. Check the [Troubleshooting Guide](./troubleshooting.md)
2. Review relevant service documentation
3. Consult the API reference for usage examples
4. Contact the development team

---

*Last updated: January 2025*
