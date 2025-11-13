from flask import request, jsonify, current_app
from flask_jwt_extended import create_access_token, jwt_required, get_jwt_identity
from auth import auth_bp
from auth.utils import hash_password, check_password
import logging

logger = logging.getLogger(__name__)

def get_user_model():
    """Get User model from app context"""
    return current_app.user_model

def get_db():
    """Get database instance from app context"""
    return current_app.db

@auth_bp.route('/register', methods=['POST', 'OPTIONS'])
def register():
    """Register a new user"""
    logger.info('Register endpoint called')
    logger.info(f'Request method: {request.method}')
    logger.info(f'Request path: {request.path}')
    logger.info(f'Request URL: {request.url}')
    logger.info(f'Request headers: {dict(request.headers)}')
    
    # Handle OPTIONS preflight request
    if request.method == 'OPTIONS':
        logger.info('Handling OPTIONS preflight request')
        response = jsonify({})
        response.headers.add('Access-Control-Allow-Origin', '*')
        response.headers.add('Access-Control-Allow-Headers', 'Content-Type, Authorization')
        response.headers.add('Access-Control-Allow-Methods', 'POST, OPTIONS')
        return response
    
    try:
        User = get_user_model()
        logger.info('User model retrieved successfully')
        
        data = request.get_json()
        logger.info(f'Request JSON data: {data}')
        
        # Validate input
        if not data or not data.get('username') or not data.get('email') or not data.get('password'):
            logger.warning('Missing required fields in registration request')
            return jsonify({'error': 'Username, email, and password are required'}), 400
        
        username = data['username'].strip()
        email = data['email'].strip().lower()
        password = data['password']
        
        logger.info(f'Processing registration for username: {username}, email: {email}')
        
        # Check if user already exists
        existing_user = User.query.filter_by(username=username).first()
        if existing_user:
            logger.warning(f'Username already exists: {username}')
            return jsonify({'error': 'Username already exists'}), 400
        
        existing_email = User.query.filter_by(email=email).first()
        if existing_email:
            logger.warning(f'Email already exists: {email}')
            return jsonify({'error': 'Email already exists'}), 400
        
        # Validate password length
        if len(password) < 6:
            logger.warning('Password too short')
            return jsonify({'error': 'Password must be at least 6 characters'}), 400
        
        # Create new user
        logger.info('Creating new user')
        db = get_db()
        user = User(
            username=username,
            email=email,
            password_hash=hash_password(password)
        )
        db.session.add(user)
        db.session.commit()
        logger.info(f'User created successfully with ID: {user.id}')
        
        # Generate JWT token
        access_token = create_access_token(identity=user.id)
        logger.info('JWT token generated successfully')
        
        response_data = {
            'message': 'User created successfully',
            'user': user.to_dict(),
            'access_token': access_token
        }
        logger.info('Registration successful')
        return jsonify(response_data), 201
    except Exception as e:
        logger.error(f'Error during registration: {str(e)}', exc_info=True)
        try:
            db = get_db()
            db.session.rollback()
        except:
            pass
        return jsonify({'error': f'Failed to create user: {str(e)}'}), 500

@auth_bp.route('/login', methods=['POST'])
def login():
    """Login user and return JWT token"""
    User = get_user_model()
    data = request.get_json()
    
    if not data or not data.get('username') or not data.get('password'):
        return jsonify({'error': 'Username and password are required'}), 400
    
    username = data['username'].strip()
    password = data['password']
    
    # Find user by username or email
    user = User.query.filter(
        (User.username == username) | (User.email == username)
    ).first()
    
    if not user or not check_password(password, user.password_hash):
        return jsonify({'error': 'Invalid username or password'}), 401
    
    # Generate JWT token
    access_token = create_access_token(identity=user.id)
    
    return jsonify({
        'message': 'Login successful',
        'user': user.to_dict(),
        'access_token': access_token
    }), 200

@auth_bp.route('/profile', methods=['GET'])
@jwt_required()
def get_profile():
    """Get current user profile"""
    User = get_user_model()
    user_id = get_jwt_identity()
    user = User.query.get(user_id)
    
    if not user:
        return jsonify({'error': 'User not found'}), 404
    
    return jsonify({
        'user': user.to_dict()
    }), 200

@auth_bp.route('/logout', methods=['POST'])
@jwt_required()
def logout():
    """Logout user (client should remove token)"""
    return jsonify({'message': 'Logout successful'}), 200

