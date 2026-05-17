# Logic Quiz App

A full-stack quiz application for practicing formal logic, developed as coursework for the **Logic App Development Lab**.

The project includes:

- a **Flutter frontend** for the quiz app
- a **Go backend** with REST APIs
- a **PostgreSQL database** running in Docker
- a **Go-based task generator** for propositional logic and first-order logic tasks

The app supports both **offline guest usage** and **logged-in user synchronization**.

---

## Project Overview

This project is a formal logic quiz app that helps users practice:

- propositional logic
- restricted first-order logic (FOL)

Users can answer quiz questions, receive explanations, view statistics, and continue learning either as guests or registered users.

The system consists of three main components:

```text
Generator  →  JSON tasks  →  Flutter Frontend  ↔  Go Backend  ↔  PostgreSQL
```

---

## Main Features

### Frontend

- Flutter-based mobile app
- Quiz screen with answer submission
- Inline explanation after each answer
- Truth table display for propositional tasks
- FOL structure display for first-order logic tasks
- Persistent statistics screen
- User guide screen
- Guest mode with local offline tasks
- Login, register, and logout flow
- Light mode and dark mode
- Persistent theme and logic mode settings
- Portrait and landscape layouts

### Backend

- REST API implemented in Go
- PostgreSQL persistence
- Docker Compose setup
- Task retrieval endpoint
- Statistics submission endpoint
- User registration and login
- bcrypt password hashing
- Token-based session handling
- Synced user profile endpoint
- Admin dashboard

### Admin Dashboard

The backend includes a simple HTML admin dashboard that supports:

- viewing tasks
- adding tasks without restarting the server
- deleting tasks
- viewing users
- deleting users
- resetting user passwords
- viewing easiest and hardest tasks based on attempt statistics

### Task Generator

The task generator creates at least 200 tasks:

- 50 propositional truth-evaluation tasks
- 50 propositional equivalence tasks
- 100 first-order logic model-checking tasks

The generator includes:

- AST-based formula representation
- propositional formula evaluation
- truth table generation
- equivalence checking
- canonicalization for duplicate reduction
- trivial formula filtering
- difficulty levels
- FOL model checking over finite structures

---

## Technologies Used

### Frontend

- Flutter
- Dart
- SharedPreferences
- HTTP package

### Backend

- Go
- `net/http`
- PostgreSQL
- Docker Compose
- bcrypt
- token-based sessions
- HTML templates for admin dashboard

### Database

- PostgreSQL
- Docker container
- SQL schema for:
  - users
  - sessions
  - tasks
  - task attempts
  - user progress
  - user preferences

### Generator

- Go
- AST data structures
- recursive formula generation
- evaluation functions
- JSON export

---

## Repository Structure

```text
coursework/
├── frontend/       # Flutter frontend app
├── serverside/     # Go backend server
├── generator/      # Go task generator
├── specification/  # coursework specification files
└── report/         # final report files
```

---

## Architecture

### Frontend Architecture

The Flutter frontend uses a centralized controller to manage:

- current user state
- task list
- selected logic mode
- selected theme mode
- quiz progress
- local statistics
- backend synchronization

Guest mode loads tasks from local bundled JSON files, while logged-in mode retrieves tasks from the backend API.

### Backend Architecture

The backend is organized into layers:

```text
handlers/     # HTTP route handling
repository/   # database access
models/       # shared data structures
config/       # configuration
db/           # database schema
```

This separation makes the backend easier to maintain and extend.

### Data Model Design

The backend separates statistics into two concepts:

- `task_attempts`: stores every submitted attempt for analytics
- `user_progress`: stores the latest state per user-task pair

This avoids duplicated user statistics while still preserving attempt history for admin analytics.

---

## API Overview

Main backend endpoints:

```text
GET  /api/tasks
POST /api/stats
POST /api/register
POST /api/login
POST /api/logout
GET  /api/me
GET  /admin
```

Example task query:

```text
GET /api/tasks?mode=fol&difficulty=medium&exclude_completed=true
```

---

## Setup Instructions

### 1. Clone the Repository

```bash
git clone <your-repository-url>
cd <your-repository-folder>
```

---

## Running the Generator

```bash
cd coursework/generator
go run .
```

This generates:

```text
tasks.json
```

The generator also validates:

- total number of tasks
- task type distribution
- difficulty distribution
- duplicate detection
- correctness of generated answers

---

## Running the Backend

### Start PostgreSQL

```bash
cd coursework/serverside
docker compose up -d
```

### Run Go Backend

```bash
go run .
```

The backend runs at:

```text
http://localhost:8080
```

Admin dashboard:

```text
http://localhost:8080/admin
```

---

## Running the Frontend

```bash
cd coursework/frontend
flutter pub get
flutter run
```

To build the Android APK:

```bash
flutter build apk --release
```

The APK output is usually located at:

```text
coursework/frontend/build/app/outputs/flutter-apk/app-release.apk
```

---

## Test User

A test user can be created through the registration screen.

Example credentials used during testing:

```text
username: asdfgh
password: asdfgh
```

Passwords are stored securely using bcrypt hashing and are not stored in plain text.

---

## Testing

Testing was performed for all three project components.

### Generator Testing

- validated task count
- checked propositional/FOL distribution
- checked difficulty distribution
- duplicate detection using canonical forms
- correctness checked through evaluation functions

### Backend Testing

Manually tested:

- task retrieval
- task filtering
- user registration
- login/logout
- token-based profile loading
- statistics submission
- admin dashboard operations

### Frontend Testing

Manually tested:

- guest mode
- logged-in mode
- quiz submission
- explanation display
- statistics persistence
- profile synchronization
- user guide screen
- portrait/landscape layouts
- APK build

---

## Key Design Decisions

### AST-Based Task Generation

Propositional formulas are represented as abstract syntax trees. This makes it easier to evaluate formulas, generate truth tables, control formula depth, and detect duplicates through canonicalization.

### Restricted FOL

FOL tasks are implemented as finite model-checking tasks. The generator uses finite domains, unary predicates, binary predicates, and quantified formulas. Function symbols are excluded to keep evaluation feasible and understandable.

### Local and Remote State Separation

Guest mode uses local persistence and bundled tasks, while logged-in users synchronize progress with the backend. This allows offline usage and account-based synchronization.

### Token-Based Authentication

After login, the backend returns a token. The frontend stores this token locally and sends it with authenticated requests. This allows session restoration after app restart and supports multiple devices.

### Separate Attempt History and User Progress

The backend stores every submitted answer in `task_attempts`, while the latest state per user-task pair is stored in `user_progress`.

This design prevents repeated attempts from incorrectly inflating user-facing statistics, while still keeping full attempt history for analytics such as easiest and hardest tasks.

---

## Current Limitations

- The admin dashboard is functional but visually simple.
- Difficulty levels are implemented but not yet used for adaptive learning.
- No advanced spaced repetition or personalized learning algorithm is implemented.
- High-score tables are not fully implemented.
- FOL task generation is template-based rather than fully random.

---

## Possible Future Improvements

- Adaptive learning based on user performance
- Spaced repetition for incorrectly answered tasks
- More detailed admin analytics
- High-score table / leaderboard
- Improved admin dashboard UI
- More advanced FOL task generation
- Better visualization of statistics

---

## Skills Demonstrated

This project demonstrates experience with:

- Flutter frontend development
- Go backend development
- REST API design
- PostgreSQL database modeling
- Docker-based local development
- authentication and session handling
- bcrypt password hashing
- persistent local storage
- full-stack integration
- formal logic task generation
- AST data structures
- data validation and testing
- admin dashboard development
