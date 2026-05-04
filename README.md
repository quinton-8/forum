# Forum

A web-based discussion forum application built with Go (Golang) and SQLite. This project provides a platform for users to register, create posts, categorize them, leave comments, and react (like/dislike) to posts and comments.

## Features

* **User Authentication:** Secure user registration and login using bcrypt for password hashing and cookie-based sessions.
* **Post Management:** Authenticated users can create posts with titles, content, and select multiple categories.
* **Categories:** Posts can be grouped into predefined categories (Technology, Sports, Gaming, Science, Music, Movies, General).
* **Commenting:** Users can engage in discussions by commenting on posts.
* **Reactions:** Users can "like" or "dislike" both posts and comments. The system supports toggling reactions.
* **Filtering:** Posts can be filtered by:
    * Category
    * "My Posts" (Posts created by the logged-in user)
    * "Liked Posts" (Posts the logged-in user has liked)
* **Responsive UI:** A custom, neatly styled frontend using HTML, CSS (Neumorphic design elements), and vanilla JavaScript.
* **Database:** Uses SQLite with WAL mode enabled for concurrent read/write operations and connection pooling.

## Prerequisites

* [Go](https://go.dev/doc/install) (Version 1.24.3 or higher recommended)
* [Make](https://www.gnu.org/software/make/) (For using the provided Makefile)
* [Air](https://github.com/air-verse/air) (Optional, for live reloading during development)
* [Docker](https://docs.docker.com/get-docker/) (Optional, for containerized deployment)

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes.

### Installation & Setup

1.  **Clone the repository:**
    ```bash
    git clone <your-repository-url>
    cd forum
    ```

2.  **Install Dependencies:**
    The project uses Go modules. Run the following command to download dependencies:
    ```bash
    go mod download
    ```

3.  **Environment Variables:**
    The application will run with default settings, but you can configure the port, database URL, and OAuth credentials by creating a `.env` file in the root directory:
    ```env
    PORT=8080
    BLUEPRINT_DB_URL=forum.db
    BASE_URL=http://localhost:8080

    # Google OAuth
    GOOGLE_CLIENT_ID=your-google-id
    GOOGLE_CLIENT_SECRET=your-google-secret

    # GitHub OAuth
    GITHUB_CLIENT_ID=your-github-id
    GITHUB_CLIENT_SECRET=your-github-secret
    ```

### Running the Application

The project includes a `Makefile` to simplify common tasks.

* **Run the application (Standard):**
    ```bash
    make run
    ```
    This will start the server, usually accessible at `http://localhost:8080`.

* **Run with Live Reload (Development):**
    If you are actively developing, use `air` to automatically reload the server when files change.
    ```bash
    make watch
    ```
    *(If `air` is not installed, the script will prompt you to install it).*

* **Build the application:**
    Compiles the Go code into a binary named `main`.
    ```bash
    make build
    ```

* **Run tests:**
    Executes the test suite.
    ```bash
    make test
    ```

* **Clean build artifacts:**
    Removes the compiled binary.
    ```bash
    make clean
    ```

### Docker Deployment

The project includes Docker support for containerized deployment.

* **Build the Docker image:**
    ```bash
    make docker-build
    ```
    This creates a Docker image named `forum:latest` using the provided Dockerfile.

* **Run the Docker container:**
    ```bash
    make docker-run
    ```
    This starts a Docker container from the `forum:latest` image, mapping port 8080.

* **Build and run (one command):**
    ```bash
    make docker-up
    ```
    This builds the Docker image and immediately runs a container.

* **Stop the Docker container:**
    ```bash
    make docker-stop
    ```
    This stops and removes the running container.

* **Remove the Docker image:**
    ```bash
    make docker-clean
    ```
    This removes the `forum:latest` image from your system.

**Note:** Docker must be installed and running on your system to use these commands. The container will be accessible at `http://localhost:8080`.

## Project Structure

* `cmd/forum/`: Contains the application entry point (`main.go`).
* `internal/`: Contains the core application logic.
    * `auth/`: Session management and middleware.
    * `database/`: SQLite database setup, migrations, and query methods (`store.go`, `sqlite.go`, `post_store.go`).
    * `handlers/`: HTTP request handlers for auth, posts, and comments.
    * `models/`: Data structures representing Users, Posts, Comments, etc.
    * `server/`: HTTP server configuration and route definitions.
* `ui/`: Contains frontend assets.
    * `templates/`: HTML templates (`.html` and `.tmpl` files).
    * `static/`: CSS stylesheets and JavaScript files.

## API / Routing Structure

* **Public Routes:**
    * `GET /`: Home page (lists all posts).
    * `GET /posts/{id}`: View a specific post and its comments.
    * `GET /register`: Registration page.
    * `POST /register`: Handle user registration.
    * `GET /login`: Login page.
    * `POST /login`: Handle user login.
    * `GET /filter`: Filter posts via query parameters (e.g., `?by=category&id=1`).
    * `GET /health`: Returns database health status.

* **Protected Routes (Requires Authentication):**
    * `GET /logout`: Log out the user.
    * `GET /posts/create`: Page to create a new post.
    * `POST /posts/create`: Handle post creation.
    * `POST /comments/create`: Add a comment to a post.
    * `POST /reactions/post`: Toggle a like/dislike on a post.
    * `POST /reactions/comment`: Toggle a like/dislike on a comment.