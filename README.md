# Golang HTTP API with MongoDB 🚀

This project is a Golang-based HTTP CRUD API that provides basic user management functionalities. It leverages MongoDB for data persistence, the `go-chi` router for request routing, and Argon2id for secure password hashing. This API serves as a foundation for building more complex applications requiring user authentication and management.

## 🚀 Key Features

- **User Management**: Create, read, and retrieve user data.
- **Secure Password Hashing**: Utilizes Argon2id for robust password protection.
- **MongoDB Integration**: Stores user data in a MongoDB database.
- **RESTful API**: Provides a clean and intuitive API for interacting with user data.
- **Environment Variable Configuration**: Uses `.env` files for flexible configuration.
- **Database Indexing**: Ensures data integrity and efficient queries with MongoDB indexes.
- **go-chi Router**: Uses lightweight `go-chi` router for request handling.

## 🛠️ Tech Stack

- **Backend**: Golang
- **Router**: `github.com/go-chi/chi/v5`
- **Database**: MongoDB
- **Password Hashing**: Argon2id (`golang.org/x/crypto/argon2`)
- **Environment Variables**: `github.com/joho/godotenv`
- **JSON Encoding/Decoding**: `encoding/json`
- **BSON**: `go.mongodb.org/mongo-driver/v2/bson`
- **MongoDB Driver**: `go.mongodb.org/mongo-driver/v2/mongo`

## 📦 Getting Started

Follow these steps to set up and run the project locally.

### Prerequisites

- Go (version 1.16 or higher)
- MongoDB installed and running
- `make` (optional, for convenience)

### Installation

1.  **Clone the repository:**

    ```bash
    git clone <repository_url>
    cd <repository_directory>
    ```

2.  **Install dependencies:**

    ```bash
    go mod download
    go mod tidy
    ```

3.  **Create a `.env` file:**

    Create a `.env` file in the root directory with the following content, replacing `<your_mongodb_uri>` with your MongoDB connection string:

    ```
    MONGODB_URI=<your_mongodb_uri>
    ```

    Example:

    ```
    MONGODB_URI=mongodb://localhost:27017
    ```

### Running Locally

1.  **Run the application:**

    ```bash
    go run main.go
    ```

    Alternatively, you can use `make`:

    ```bash
    make run
    ```

    The server will start on port 8000. You can access the API endpoints at `http://localhost:8000/app`.

## 📂 Project Structure

```
.
├── .env                   # Environment variables configuration
├── main.go                # Entry point of the application
├── go.mod                 # Go module definition
├── go.sum                 # Go module checksums
├── Makefile               # Make tasks for common operations
├── src
│   ├── controller         # Controller functions for handling requests
│   │   └── user.go      # User controller
│   ├── model              # Data models
│   │   └── user.go      # User model
│   ├── router             # Routing configuration
│   │   ├── main.go      # Main router
│   │   └── user.go      # User router
│   └── utils              # Utility functions
│       ├── argon.go     # Argon2id password hashing
│       └── db.go        # Database connection
```

## 💻 Usage

Once the application is running, you can access the following endpoints:

-   `GET /app/user`: Retrieve all users.
-   `GET /app/user/{id}`: Retrieve a specific user by ID.
-   `POST /app/user`: Create a new user.

Example using `curl`:

```bash
# Create a new user
curl -X POST -H "Content-Type: application/json" -d '{"username": "testuser", "password": "password123", "email": "test@example.com"}' http://localhost:8000/app/user

# Get all users
curl http://localhost:8000/app/user
```

## 📸 Screenshots

(Add screenshots of your application here to showcase its functionality)

## 🤝 Contributing

Contributions are welcome! Please follow these steps:

1.  Fork the repository.
2.  Create a new branch for your feature or bug fix.
3.  Make your changes and commit them with descriptive messages.
4.  Push your changes to your fork.
5.  Submit a pull request.

## 📝 License

This project is licensed under the [MIT License](LICENSE).

## 📬 Contact

If you have any questions or suggestions, feel free to contact me at [your-email@example.com](mailto:your-email@example.com).

## 💖 Thanks

Thank you for checking out this project! I hope it's helpful.

This README is written by [readme.ai](https://readme-generator-phi.vercel.app/).
