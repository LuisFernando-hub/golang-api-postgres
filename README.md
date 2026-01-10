# Go Product API (Study Project) 🚀

This is a RESTful API built with **Go (Golang)** for educational purposes. It demonstrates a clean architecture approach using **Model, Usecase, Repository, and Controller** layers, containerized with **Docker Compose**.

## 🛠 Tech Stack
*   **Language:** [Go (Golang)](go.dev)
*   **Framework:** Gin Gonic (HTTP Web Framework)
*   **Database:** PostgreSQL
*   **Containerization:** [Docker & Docker Compose](www.docker.com)

## 📂 Architecture Layers
To keep the code maintainable and testable, the project is structured as follows:
- **Model:** Defines the data structures (entities).
- **Repository:** Handles direct database communication (SQL queries).
- **Usecase:** Contains the business logic.
- **Controller:** Manages HTTP requests and responses.

## 🗄 Database Schema
The application uses a PostgreSQL table named `product`:
```sql
CREATE TABLE product (
    id SERIAL PRIMARY KEY,
    product_name VARCHAR(50) NOT NULL,
    price NUMERIC(10,2) NOT NULL
);
```
## Routes Definition (JSON)
```sql
[
  {
    "method": "GET",
    "endpoint": "/products",
    "description": "List all products"
  },
  {
    "method": "POST",
    "endpoint": "/products",
    "description": "Create a new product"
  },
  {
    "method": "GET",
    "endpoint": "/products/:productId",
    "description": "Get details of a specific product"
  }
]
```

## 🚀 How to Run
Make sure you have Docker Desktop installed.
Clone the repository.
Run the following command to start the application and database:
```sql 
docker-compose up --build
```
