# 🇳🇬 Nigeria Online Voting Application

A Go-based electronic voting application prototype exploring digital voter participation, election administration, ballot processing and election result management.

The project aims to provide a structured software foundation for managing digital election workflows, with an emphasis on authentication, administrative oversight, voter verification and responsible ballot handling.

> **Project status:** Development prototype. This project is not certified, approved or authorized for conducting official Nigerian elections. It has not been independently audited or approved for production election use.

## 📌 Project Overview

The Nigeria Online Voting Application is a backend-focused web application built with Go (Golang).

It explores how digital technologies can support election administration and voting workflows through a modular application architecture.

The application separates HTTP handlers, business services, repositories, middleware, data models and validation logic to support maintainability and future development.

## 🎯 Project Objectives

- Explore digital election management workflows.
- Provide structured voter registration and authentication.
- Support voter identity verification workflows.
- Organize election, political party, position and candidate management.
- Implement ballot submission and vote-processing workflows.
- Provide administrative election management capabilities.
- Explore duplicate-voting prevention mechanisms.
- Support election result retrieval.

## ⚙️ Technology Stack

| Technology | Purpose |
|---|---|
| Go (Golang) | Backend application development |
| PostgreSQL | Relational database integration |
| JSON | Local application data storage |
| HTML | Web page templates |
| CSS | User interface styling |
| Git & GitHub | Version control and source management |

**Go dependencies:**
- `github.com/lib/pq`
- `golang.org/x/crypto`

## 🚀 Application Modules

The repository is organized into the following application components:

| Module | Responsibility |
|---|---|
| Handlers | HTTP requests and responses |
| Middleware | Authentication and administrative access controls |
| Models | Application data structures |
| Services | Business logic and workflows |
| Repositories | Data access and persistence |
| Validators | Input validation |
| Migrations | Database schema management |
| Sessions | Session-related functionality |
| Providers | Supporting application integrations |
| Templates | Web interface |
| Static | CSS and static resources |

## 🗳️ Application Capabilities

The current application code includes routes and components for:

**Voter-facing workflows**
- Account registration and login.
- User dashboard and profile.
- Voter verification.
- Voting token requests.
- Voting booth access.
- Ballot submission.

**Administrative workflows**
- Administrative dashboard.
- Voter verification review.
- Approval and rejection workflows.
- Election creation and management.
- Election scheduling, opening and closing.
- Political party management.
- Position management.
- Candidate approval and management.
- Election result retrieval.

These are implemented application routes and development capabilities; their correctness and security require further testing.

## 🧪 Diagnostic Testing

The repository includes a shell script:

`test_lifecycle.sh`

It is intended to exercise an election lifecycle involving:

1. Election initialization.
2. Ballot submission.
3. Duplicate ballot submission testing.
4. Election result retrieval.

The diagnostic script requires endpoint and server configuration to be aligned with the current application before it can be treated as a working automated test.

## 📂 Project Structure

```text
nigeriaonlinevotingapp/
│
├── data/
├── handlers/
├── middleware/
├── migrations/
├── models/
├── providers/
├── repositories/
├── scripts/
├── services/
├── sessions/
├── static/
│   └── css/
├── templates/
├── validators/
│
├── main.go
├── go.mod
├── go.sum
├── test_lifecycle.sh
└── README.md
```

## 💻 Development Requirements

To work on this project, you will need:

- Go 1.25.0 or compatible supported version.
- PostgreSQL.
- Git.
- A code editor such as Visual Studio Code.

## 🔧 Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/antenyijoseph20-glitch/nigeriaonlinevotingapp.git
```

### 2. Enter the project directory

```bash
cd nigeriaonlinevotingapp
```

### 3. Download dependencies

```bash
go mod download
```

### 4. Configure the database

Set up a PostgreSQL database and configure the application's database connection securely before running the application.

Database credentials and cryptographic secrets should be supplied through environment-based configuration rather than hard-coded source-code values.

### 5. Run the application

```bash
go run .
```

The current server configuration uses port `8080`.

**Note:** Successful startup depends on completing the required database and configuration setup.

## 🔐 Security and Responsible Development

Election-related applications require particularly careful security engineering.

This project is a development prototype. Important areas requiring further implementation, verification and independent assessment include:

- Secure credential and secret management.
- Voter identity verification.
- Authentication and authorization.
- Ballot privacy and anonymity.
- Duplicate-voting prevention.
- Database integrity and transaction handling.
- Audit logging and accountability.
- Protection against unauthorized access and manipulation.
- Independent security testing.
- Accessibility and system reliability.

No claim of cryptographic election security, guaranteed anonymity or production readiness is made.

## 🛠️ Future Development

Potential areas for continued development include:

- Improved database configuration and management.
- Expanded automated testing.
- Stronger identity verification workflows.
- Comprehensive audit and monitoring capabilities.
- Improved ballot integrity controls.
- Security assessment and penetration testing.
- Improved user interface and accessibility.
- Documentation of system architecture and API endpoints.

## 👨‍💻 Developer

**Antenyi Joseph Ochohepo**

Junior Software Developer | Business Administration Graduate | Technology Enthusiast

- GitHub: https://github.com/antenyijoseph20-glitch
- LinkedIn: https://www.linkedin.com/in/antenyijoseph-727a21181
- Portfolio: https://antenyijoseph20-glitch.github.io/portfolio/

## 📄 License

No license has currently been specified for this repository. All rights are reserved unless a license is subsequently added.

---

*Built as a software development and civic technology learning project, with an interest in exploring responsible digital solutions for Nigeria.*
