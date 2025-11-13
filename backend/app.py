from flask import Flask, request
from flask_sqlalchemy import SQLAlchemy
from flask_migrate import Migrate
from flask_jwt_extended import JWTManager
from flask_cors import CORS
from config import config
import logging

# Configure logging
logging.basicConfig(
    level=logging.DEBUG,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

db = SQLAlchemy()
migrate = Migrate()
jwt = JWTManager()

def create_app(config_name='default'):
    app = Flask(__name__)
    app.config.from_object(config[config_name])
    
    # Initialize extensions
    db.init_app(app)
    migrate.init_app(app, db)
    jwt.init_app(app)
    # CORS configuration - permissive for development
    # For production, restrict origins and methods
    CORS(app, 
         resources={r"/api/*": {
             "origins": ["http://localhost:5173", "http://127.0.0.1:5173"],
             "methods": ["GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"],
             "allow_headers": ["Content-Type", "Authorization", "X-Requested-With"],
             "supports_credentials": True
         }},
         supports_credentials=True)
    
    # Request logging middleware
    @app.before_request
    def log_request_info():
        logger.info(f'Request: {request.method} {request.path}')
        logger.info(f'Headers: {dict(request.headers)}')
        logger.info(f'Origin: {request.headers.get("Origin")}')
        if request.is_json:
            logger.info(f'JSON Data: {request.get_json()}')
        elif request.form:
            logger.info(f'Form Data: {request.form}')
    
    @app.after_request
    def log_response_info(response):
        logger.info(f'Response: {response.status_code} for {request.method} {request.path}')
        logger.info(f'Response Headers: {dict(response.headers)}')
        return response
    
    # Initialize models with db (must be done before importing routes)
    from models import create_user_model
    User = create_user_model(db)
    # Store models and db in app context for access in routes
    app.user_model = User
    app.db = db
    
    # Register blueprints (import after models are initialized)
    from auth import auth_bp
    
    app.register_blueprint(auth_bp, url_prefix='/api/auth')
    
    # Log all registered routes
    logger.info('Registered routes:')
    for rule in app.url_map.iter_rules():
        logger.info(f'  {rule.rule} -> {rule.endpoint} [{", ".join(rule.methods)}]')
    
    # Create tables
    with app.app_context():
        db.create_all()
    
    return app

if __name__ == '__main__':
    app = create_app()
    app.run(debug=True, port=5000)

