
# 🚀 Go Fiber Todo API (Clean Architecture)

A **production-ready REST API** built with **Go + Fiber + MongoDB**, structured using **Clean Architecture principles**.

This project is designed to be:

* Beginner friendly
* Scalable
* Easy to maintain
* A reusable template for future backend projects

---

## 📌 Why This Project Exists

Most tutorials:

* Put everything in `main.go`
* Use global variables
* Break instantly when the project grows

This project teaches you:

* How **real backend engineers structure Go projects**
* How to **separate responsibilities**
* How to build APIs that scale from **small apps → production systems**

---

## 🧠 What Is Clean Architecture? (Simple Explanation)

Clean Architecture means:

> **Business logic should not depend on frameworks, databases, or UI**

### In simple words:

* HTTP code should not talk directly to MongoDB
* Database logic should not know about Fiber
* Each layer has **one responsibility**

Think in layers:

```
HTTP → Handler → Service → Repository → Database
```

Each layer talks **only to the next layer**.

---

## 📁 Project Folder Structure

```
todo-app/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
│
├── internal/
│   ├── config/              # Environment & configuration
│   │   └── env.go
│   │
│   ├── database/            # Database connections
│   │   └── mongo.go
│   │
│   ├── models/              # Data models
│   │   └── todo.model.go
│   │
│   ├── repositories/        # Database logic (CRUD)
│   │   └── todo.repo.go
│   │
│   ├── services/            # Business logic
│   │   └── todo.service.go
│   │
│   ├── handlers/            # HTTP handlers (Fiber)
│   │   └── todo.handler.go
│   │
│   ├── routes/              # Route definitions
│   │   └── routes.go
│   │
│   └── server/              # App setup (Fiber, middleware)
│       └── fiber.go
│
├── client/                  # Frontend (optional)
├── .env                     # Environment variables
├── go.mod
├── README.md
```

---

## 🔍 Layer-by-Layer Explanation (Very Important)

### 1️⃣ `cmd/server/main.go`

**Purpose:**
Entry point of the application.

✅ Only starts the server
❌ No business logic

```go
func main() {
	server.Start()
}
```

---

### 2️⃣ `internal/config`

**Purpose:**
Load environment variables.

Why?

* `.env` should not be loaded in production
* Keeps config logic isolated

---

### 3️⃣ `internal/database`

**Purpose:**
Create database connections.

Rules:

* Only connection logic
* No queries here

---

### 4️⃣ `internal/models`

**Purpose:**
Define data structures.

Example:

```go
type Todo struct {
	ID        primitive.ObjectID
	Completed bool
	Body      string
}
```

Models are **shared across layers**.

---

### 5️⃣ `internal/repositories`

**Purpose:**
Talk to the database.

Responsibilities:

* Mongo queries
* Insert / Update / Delete
* No HTTP, no Fiber

Think:

> “How do I store and retrieve data?”

---

### 6️⃣ `internal/services`

**Purpose:**
Business logic.

Examples:

* Validation
* Rules
* Decisions

Think:

> “What should happen when a user creates a todo?”

---

### 7️⃣ `internal/handlers`

**Purpose:**
Handle HTTP requests.

Responsibilities:

* Parse request
* Call service
* Return response

❌ No database queries here

---

### 8️⃣ `internal/routes`

**Purpose:**
Register routes.

Keeps routing clean and readable.

---

### 9️⃣ `internal/server`

**Purpose:**
Application wiring.

This is where:

* Fiber is initialized
* Middleware is added
* All layers are connected

---

## 🔁 Request Flow (Very Important)

When client calls:

```
GET /api/todos
```

Flow:

```
Route → Handler → Service → Repository → MongoDB
```

Response goes back the same way.

This separation makes:

* Debugging easier
* Testing easier
* Code cleaner

---

## ⚙️ Environment Variables

Create a `.env` file:

```env
PORT=5000
MONGODB_URI=mongodb+srv://user:pass@cluster.mongodb.net
ENV=development
```

---

## ▶️ How to Run

```bash
go mod tidy
go run cmd/server/main.go
```

---

## 🧪 How This Scales in Real Projects

Later you can easily add:

* JWT authentication
* Role-based access
* Logging (Zap)
* Metrics (Prometheus)
* Docker & Kubernetes
* Microservices

Without rewriting your app.

---

## 📚 Learning Path (Recommended for You)

Since you’re a beginner, follow this order:

1. Understand **handlers → services → repositories**
2. Refactor one feature fully
3. Add validation in service layer
4. Add error handling
5. Add tests (later)

👉 Don’t rush frameworks.
👉 Master structure first.

---

## 🧠 Golden Rules (Remember Forever)

* **No DB code in handlers**
* **No HTTP code in repositories**
* **Small files > big files**
* **Readable code > clever code**

---

## ⭐ Final Advice (From a Backend Engineer)

If you:

* Follow this structure
* Build 3–4 small projects
* Keep refactoring

You’ll think like a **real backend engineer**, not a tutorial copy-pasters.

---

If you want next:

* Clean Architecture **diagram**
* Unit testing guide
* JWT auth in this structure
* Docker production setup

Just tell me 🔥














# 🧠 Mastering Backend Clean Architecture (Go + Fiber)

> This repository is not just a project.  
> It is a **learning reference** for building **production-grade backend systems** using **Clean Architecture**.

If you understand everything written here and apply it in 3–5 projects,  
you will **think like a backend engineer**, not a tutorial follower.

---

## 📌 What You Will Learn From This Project

- How **real backend systems are structured**
- What **Clean Architecture actually means** (without academic jargon)
- How to separate:
  - Transport layer (HTTP)
  - Business logic
  - Data access
- How to scale a project **without rewriting everything**
- How to avoid beginner mistakes that hurt later

---

## 🧠 What Is Clean Architecture? (Backend Perspective)

Clean Architecture is about **dependency control**.

### Core rule:
> **Inner layers must not depend on outer layers**

That’s it.

Everything else is implementation detail.

---

## 🧱 Architecture Layers (High-Level)

```

┌──────────────────────────┐
│      Transport Layer     │  → HTTP, Fiber, REST, gRPC
├──────────────────────────┤
│      Handler Layer       │  → Request / Response mapping
├──────────────────────────┤
│     Service Layer        │  → Business logic
├──────────────────────────┤
│   Repository Layer       │  → Data access logic
├──────────────────────────┤
│     Database Layer       │  → MongoDB / PostgreSQL
└──────────────────────────┘

```

### Flow of control:
```

Request → Handler → Service → Repository → Database

```

### Flow of dependency:
```

Database ← Repository ← Service ← Handler ← Transport

```

---

## ❌ What Beginners Usually Do (Wrong)

- Database queries inside handlers
- Global variables everywhere
- One `main.go` file with 1000 lines
- Business rules mixed with HTTP logic
- Tight coupling to frameworks

These **work short-term**, but **fail long-term**.

---

## ✅ What This Project Enforces (Right)

- Single responsibility per layer
- Explicit dependencies
- Replaceable frameworks
- Testable business logic
- Production-ready structure

---

## 📁 Folder Structure (Industry-Grade)

```

todo-app/
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── config/              # Environment & configuration
│   ├── database/            # DB connections
│   ├── models/              # Core data models
│   ├── repositories/        # Data access layer
│   ├── services/            # Business logic layer
│   ├── handlers/            # HTTP handlers
│   ├── routes/              # Route registration
│   └── server/              # App bootstrap
│
├── client/                  # Optional frontend
├── .env
├── go.mod
└── README.md

```

---

## 🧠 Layer-by-Layer Deep Explanation

---

## 1️⃣ Transport Layer (HTTP / Fiber)

**What it is**
- Fiber
- REST
- HTTP concepts

**What it should do**
- Receive HTTP requests
- Send HTTP responses

**What it must NOT do**
- Business decisions
- Database queries

📌 *Transport is replaceable.*
You should be able to switch from:
- Fiber → Gin
- REST → gRPC  
without touching business logic.

---

## 2️⃣ Handler Layer (`internal/handlers`)

**Purpose**
- Convert HTTP → application calls

**Responsibilities**
- Parse request body
- Read params
- Call service
- Return response

**Forbidden**
- MongoDB queries
- Complex logic

📌 Think:
> “Handlers translate HTTP language into application language”

---

## 3️⃣ Service Layer (`internal/services`)

**This is the heart of your backend.**

**Responsibilities**
- Business rules
- Validation
- Decision making

Examples:
- Can user create todo?
- Is input valid?
- What happens on duplicate data?

**Allowed**
- Call repositories
- Return domain data

**Forbidden**
- HTTP logic
- Fiber imports
- MongoDB imports

📌 If your service layer is clean, your backend is clean.

---

## 4️⃣ Repository Layer (`internal/repositories`)

**Purpose**
- Data access abstraction

**Responsibilities**
- CRUD operations
- Database queries
- Mapping DB data → models

**Important rule**
> Repositories don’t know **who** uses the data.

They just store and retrieve.

---

## 5️⃣ Database Layer (`internal/database`)

**Purpose**
- Connection setup
- Ping / health checks

**Only one job**
> “Give me a database connection”

No queries here.

---

## 6️⃣ Models Layer (`internal/models`)

**Purpose**
- Core data structures

Models represent:
- What your system understands
- Independent of transport or DB

📌 Models should survive even if:
- DB changes
- Framework changes

---

## 🔁 Complete Request Lifecycle

Example:
```

POST /api/todos

```

### Step-by-step:
1. Fiber receives request
2. Route forwards to handler
3. Handler parses request
4. Service validates logic
5. Repository writes to DB
6. Response travels back

📌 Each layer does **one thing only**.

---

## ⚙️ Environment & Configuration

### Why config layer exists
- Prevent leaking env logic everywhere
- Control dev vs prod behavior

Example:
```

ENV=development
PORT=5000
MONGODB_URI=...

```

---

## 🧪 Testing Strategy (Mental Model)

You test **from inside out**:

1. Service tests (most important)
2. Repository tests
3. Handler tests
4. Integration tests (optional)

📌 If business logic is hard to test, architecture is wrong.

---

## 🧠 Clean Architecture Golden Rules

- No HTTP in services
- No DB in handlers
- No globals
- Explicit dependencies
- Small files
- Readability > cleverness

---

## 🚀 How This Scales in Real Systems

With this structure, you can add:

- JWT authentication
- Role-based access
- Logging (Zap)
- Metrics (Prometheus)
- Message queues
- Microservices

Without rewriting core logic.

---

## 📚 Learning Roadmap (Very Important)

If you’re a beginner, follow this order:

1. Understand request flow
2. Build CRUD using this structure
3. Add validation in services
4. Add error types
5. Add auth
6. Add tests
7. Add Docker

Don’t rush.

---

## 🧠 Mental Shift You Must Make

Stop thinking:
> “How do I make this work?”

Start thinking:
> “Where does this logic belong?”

That’s when you become a backend engineer.

---

## ⭐ Final Advice (Read This Twice)

Clean Architecture is not about folders.  
It is about **discipline**.

If you:
- Follow this structure
- Keep refactoring
- Respect layer boundaries

You will build systems that **last years**, not weeks.

---

Happy building 🚀  
Backend is a long game — play it right.
```

\
