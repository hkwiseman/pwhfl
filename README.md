# PWHFL - Hockey Fantasy Sports Application

A full-stack web application for hockey fantasy sports built with Vue 3 and Flask.

## Project Structure

This is a monorepo containing both frontend and backend:

```
pwhfl/
├── backend/          # Flask backend application
│   ├── auth/         # Authentication blueprint
│   ├── app.py        # Flask application entry point
│   ├── config.py     # Configuration management
│   ├── models.py     # Database models
│   └── requirements.txt
├── frontend/         # Vue 3 frontend application
│   ├── src/
│   │   ├── components/
│   │   ├── router/   # Vue Router configuration
│   │   ├── services/ # API service layer
│   │   ├── store/    # Pinia state management
│   │   └── views/    # Page components
│   ├── package.json
│   └── vite.config.js
└── README.md
```

## Features

- User authentication (register, login, logout)
- JWT-based authentication
- Protected routes
- User profile management
- Modern, responsive UI

## Prerequisites

- Python 3.8+
- Node.js 16+ and npm
- Virtual environment tool (venv or virtualenv)

## Setup Instructions

### Backend Setup

1. Navigate to the backend directory:
   ```bash
   cd backend
   ```

2. Create a virtual environment:
   ```bash
   python -m venv venv
   ```

3. Activate the virtual environment:
   - On macOS/Linux:
     ```bash
     source venv/bin/activate
     ```
   - On Windows:
     ```bash
     venv\Scripts\activate
     ```

4. Install dependencies:
   ```bash
   pip install -r requirements.txt
   ```

5. Create a `.env` file in the backend directory (copy from `.env.example` if available):
   ```env
   FLASK_APP=app.py
   FLASK_ENV=development
   SECRET_KEY=your-secret-key-here-change-in-production
   JWT_SECRET_KEY=your-jwt-secret-key-here-change-in-production
   DATABASE_URL=sqlite:///pwhfl.db
   ```

6. Initialize the database:
   ```bash
   flask db init
   flask db migrate -m "Initial migration"
   flask db upgrade
   ```

7. Run the Flask development server:
   ```bash
   python app.py
   ```

   The backend will be available at `http://localhost:5000`

### Frontend Setup

1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Create a `.env` file in the frontend directory (optional, defaults are set):
   ```env
   VITE_API_URL=http://localhost:5000/api
   ```

4. Run the development server:
   ```bash
   npm run dev
   ```

   The frontend will be available at `http://localhost:5173`

## Running the Application

1. Start the backend server (from `backend/` directory):
   ```bash
   python app.py
   ```

2. Start the frontend server (from `frontend/` directory in a new terminal):
   ```bash
   npm run dev
   ```

3. Open your browser and navigate to `http://localhost:5173`

## API Endpoints

### Authentication

- `POST /api/auth/register` - Register a new user
  - Body: `{ "username": "string", "email": "string", "password": "string" }`
  
- `POST /api/auth/login` - Login user
  - Body: `{ "username": "string", "password": "string" }`
  
- `GET /api/auth/profile` - Get current user profile (requires authentication)
  
- `POST /api/auth/logout` - Logout user (requires authentication)

## Development

### Backend

- The backend uses Flask with SQLAlchemy for database management
- Database migrations are handled by Flask-Migrate
- JWT tokens are used for authentication
- CORS is configured to allow requests from the frontend

### Frontend

- Vue 3 with Composition API
- Vue Router for routing
- Pinia for state management
- Axios for HTTP requests
- Vite for build tooling

## Building for Production

### Backend

The backend can be deployed using any WSGI server (e.g., Gunicorn, uWSGI).

### Frontend

Build the frontend for production:
```bash
cd frontend
npm run build
```

The production build will be in the `frontend/dist/` directory.

## License

[Add your license here]
