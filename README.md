# AdalQarau

> **Адал Қарау** (каз. "честный взгляд") — система анализа государственных закупок Республики Казахстан с функциями выявления коррупционных рисков.

## 🎯 Целевые метрики v2.0

| Метрика               | v1.x     | v2.0 Target   |
| --------------------- | -------- | ------------- |
| API Response (p95)    | 500ms+   | < 100ms       |
| Аналитические запросы | 130-270s | < 1s          |
| Поиск                 | 2-3s     | < 50ms        |
| Uptime                | ~95%     | 99.9%         |
| Fraud Detection       | Нет      | 8 индикаторов |
| Архитектура           | Монолит  | Микросервисы  |

## 🏗️ Архитектура

- **Repository Structure:** Monorepo
- **Backend:** Go 1.24, Connect RPC + REST Gateway, 3-layer architecture
- **Frontend:** TypeScript, Vite, Tailwind CSS v4, Vue 3
- **Databases:** PostgreSQL (OLTP), ClickHouse (OLAP), Neo4j (Graph), Meilisearch (Search), Dragonfly (Cache)
- **Messaging:** Redpanda (Kafka-compatible)
- **Infrastructure:** K3s (Kubernetes), Gitea, Woodpecker CI, ArgoCD

## 🚀 Quick Start

### Prerequisites

- Go 1.24+
- Node.js 24+
- pnpm 9+
- Docker & Docker Compose
- just (command runner)

### First Time Setup

```bash
# Clone repository
git clone git@github.com:DACA-Project/adalqarau.git
cd adalqarau

# Bootstrap project (installs deps, starts databases, runs migrations)
just bootstrap

# Start development
just dev
```

### Development

```bash
# Backend only
just backend-dev

# Frontend only
just frontend-dev

# Run tests
just test

# Generate code (proto, types)
just gen

# Lint & format
just lint
just format
```

## 📁 Monorepo Structure

```
adalqarau/
├── backend/          # Go microservices
│   ├── proto/        # Protobuf definitions
│   ├── pkg/          # Shared Go packages
│   ├── services/     # Microservices
│   └── migrations/   # Database migrations
├── frontend/         # Vue 3 SPA
│   └── src/          # Feature-Sliced Design structure
├── infra/            # Terraform, Ansible, K8s
├── helm/             # Helm charts
├── docs/             # Documentation
└── scripts/          # Utility scripts
```

## 📚 Documentation

- **[📋 Implementation Plan](Plan.md)** - Complete v2.0 roadmap with phases and tasks
- [Architecture Decisions](docs/architecture/decisions/)
- [Development Guide](docs/development/getting-started.md)
- [API Documentation](docs/api/)
- [Deployment Guide](docs/operations/deployment.md)

## 🔧 Backend Services

- **auth-svc** - JWT authentication & user management
- **core-api** - CRUD for contracts, companies, tenders
- **analytics-api** - Dashboards, aggregations, exports (ClickHouse)
- **fraud-api** - Risk scoring, pattern detection (Neo4j)
- **search-api** - Full-text search, autocomplete (Meilisearch)
- **sync-jobs** - goszakup.gov.kz synchronization
- **notification-svc** - Telegram/email notifications

## 🎨 Frontend Features

- Real-time search with fuzzy matching
- Interactive company network visualization
- Fraud risk indicators dashboard
- Advanced filtering and analytics
- Multi-format data export (XLSX, CSV)
- Dark/Light theme support

## 📊 Key Features

### Fraud Detection (8 Indicators)

1. **Contract Sum Increase** - Увеличение суммы договора
2. **Partnership Intensity** - Интенсивность партнерства
3. **Accelerated Payments** - Ускоренные платежи
4. **Super Dumping** - Суперпадение цены
5. **Minimal Dumping** - Минимальное падение
6. **Joint Bidders** - Совместные участники
7. **Anomalous Prices** - Аномальные цены
8. **Contract Fragmentation** - Дробление договоров

## 👥 Team

| Role                 | Responsibility                                 |
| -------------------- | ---------------------------------------------- |
| Тимлид               | Архитектура, backend (Go), DevOps, координация |
| Backend-разработчик  | Go-разработка, API, интеграции                 |
| Frontend-разработчик | TypeScript, UI/UX, компоненты                  |
| Аналитик             | Требования, тестирование, документация         |

## 📝 Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development workflow and coding standards.

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

## 🔗 Links

- [Project Plan](Plan.md)
- [Issues](https://github.com/DACA-Project/adalqarau/issues)
- [Milestones](https://github.com/DACA-Project/adalqarau/milestones)
