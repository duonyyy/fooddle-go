-- ============================================================
-- FOODDIE-GO DATABASE SCHEMA - PostgreSQL
-- Generated: 2026-01-30
-- Migration order: Tables created with dependencies first
-- ============================================================

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ==================== ENUMS ====================

CREATE TYPE order_status AS ENUM ('pending', 'confirmed', 'delivering', 'shipper_received', 'completed', 'canceled', 'processing_payment');
CREATE TYPE delivery_type AS ENUM ('asap', 'scheduled');
CREATE TYPE shipping_status AS ENUM ('PENDING', 'SHIPPING', 'DELIVERED', 'CANCELLED', 'RETURNED', 'COMPLETED');
CREATE TYPE checkout_status AS ENUM ('PENDING', 'COMPLETED', 'FAILED', 'CANCELLED');
CREATE TYPE restaurant_status AS ENUM ('pending', 'approved', 'rejected');
CREATE TYPE review_type AS ENUM ('food', 'shipper');
CREATE TYPE promotion_type AS ENUM ('FOOD_DISCOUNT', 'SHIPPING_DISCOUNT');
CREATE TYPE certificate_status AS ENUM ('PENDING', 'APPROVED', 'REJECTED');
CREATE TYPE conversation_type AS ENUM ('customer_shop', 'customer_shipper', 'support');
CREATE TYPE auth_provider AS ENUM ('email', 'google', 'facebook');
CREATE TYPE default_role AS ENUM ('super_admin', 'administrator', 'user', 'shop_owner', 'shipper');

-- ==================== MIGRATION LEVEL 1: No Dependencies ====================

-- 1. ROLES
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name default_role UNIQUE DEFAULT 'user',
    display_name VARCHAR(255),
    description TEXT,
    is_system BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 2. PERMISSIONS
CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255),
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 3. ROLE_PERMISSIONS (Junction Table for N-N relationship)
CREATE TABLE role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- 4. CATEGORIES
CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255),
    image VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 5. PROMOTIONS
CREATE TABLE promotions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) UNIQUE NOT NULL,
    type promotion_type DEFAULT 'FOOD_DISCOUNT',
    description TEXT,
    discount_percent DECIMAL(10,2),
    discount_amount DECIMAL(10,2),
    min_order_value DECIMAL(10,2),
    max_discount_amount DECIMAL(10,2),
    image VARCHAR(500),
    start_date TIMESTAMP,
    end_date TIMESTAMP,
    number_of_used INTEGER DEFAULT 0,
    max_usage INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 6. SYSTEM_CONSTRAINTS (Singleton configuration table)
CREATE TABLE system_constraints (
    id SERIAL PRIMARY KEY,
    min_completion_rate FLOAT DEFAULT 0.7,
    min_total_orders INTEGER DEFAULT 10,
    max_active_deliveries INTEGER DEFAULT 3,
    max_delivery_distance FLOAT DEFAULT 30,
    min_shipper_rating FLOAT DEFAULT 3.5,
    max_delivery_time_min INTEGER DEFAULT 45,
    base_distance_km FLOAT DEFAULT 5,
    base_shipping_fee INTEGER DEFAULT 15000,
    tier2_distance_km FLOAT DEFAULT 10,
    tier2_shipping_fee INTEGER DEFAULT 25000,
    tier3_shipping_fee INTEGER DEFAULT 35000,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ==================== MIGRATION LEVEL 2: Depends on Level 1 ====================

-- 7. USERS
CREATE TABLE users (
    id VARCHAR(28) PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE,
    name VARCHAR(255),
    phone VARCHAR(20) UNIQUE,
    avatar VARCHAR(500),
    birthday DATE NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMP,
    last_active_at TIMESTAMP,
    auth_provider auth_provider DEFAULT 'email',
    google_id VARCHAR(255),
    reset_password_token VARCHAR(255),
    reset_password_expires TIMESTAMP,
    -- Foreign Keys
    role_id UUID REFERENCES roles(id) ON DELETE SET NULL,
    -- Shipper Delivery Stats
    completed_deliveries INTEGER DEFAULT 0,
    failed_deliveries INTEGER DEFAULT 0,
    active_deliveries INTEGER DEFAULT 0,
    rejected_orders INTEGER DEFAULT 0,
    -- Shipper Rating
    average_rating FLOAT DEFAULT 5.0,
    total_ratings INTEGER DEFAULT 0,
    -- Shipper Time Metrics
    average_delivery_time FLOAT DEFAULT 0,
    response_time_minutes FLOAT DEFAULT 0,
    on_time_deliveries INTEGER DEFAULT 0,
    late_deliveries INTEGER DEFAULT 0,
    -- Shipper Earnings
    total_earnings FLOAT DEFAULT 0,
    monthly_earnings FLOAT DEFAULT 0,
    weekly_earnings FLOAT DEFAULT 0,
    daily_earnings FLOAT DEFAULT 0
);
CREATE INDEX idx_users_role ON users(role_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_phone ON users(phone);

-- ==================== MIGRATION LEVEL 3: Depends on Level 2 ====================

-- 8. ADDRESSES
CREATE TABLE addresses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    street VARCHAR(500) NOT NULL,
    ward VARCHAR(255),
    district VARCHAR(255),
    city VARCHAR(255) NOT NULL,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    is_default BOOLEAN DEFAULT FALSE,
    is_temporary BOOLEAN DEFAULT FALSE,
    label VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    user_id VARCHAR(28) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX idx_addresses_user ON addresses(user_id);

-- 9. SHIPPER_CERTIFICATE_INFOS
CREATE TABLE shipper_certificate_infos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cccd VARCHAR(20),
    driver_license VARCHAR(50),
    status certificate_status DEFAULT 'PENDING',
    verified_at TIMESTAMP,
    user_id VARCHAR(28) UNIQUE REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX idx_shipper_cert_status ON shipper_certificate_infos(status);

-- 10. RESTAURANTS
CREATE TABLE restaurants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20),
    description TEXT,
    avatar VARCHAR(500),
    background_image VARCHAR(500),
    address TEXT,
    latitude FLOAT,
    longitude FLOAT,
    open_time VARCHAR(10),
    close_time VARCHAR(10),
    license_code VARCHAR(100),
    certificate_image VARCHAR(500),
    status restaurant_status DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    owner_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    address_id UUID REFERENCES addresses(id) ON DELETE SET NULL
);
CREATE INDEX idx_restaurants_owner ON restaurants(owner_id);
CREATE INDEX idx_restaurants_status ON restaurants(status);

-- 11. NOTIFICATIONS
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    description TEXT,
    content TEXT,
    type VARCHAR(50),
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    receive_user VARCHAR(28) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX idx_notifications_user ON notifications(receive_user);
CREATE INDEX idx_notifications_unread ON notifications(receive_user, is_read) WHERE is_read = FALSE;

-- ==================== MIGRATION LEVEL 4: Depends on Level 3 ====================

-- 12. FOODS
CREATE TABLE foods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255),
    description TEXT,
    image VARCHAR(500),
    image_urls TEXT,
    status VARCHAR(50),
    tag VARCHAR(100),
    price DECIMAL(10,2),
    discount_percent DECIMAL(5,2),
    rating DECIMAL(3,2),
    sold_count INTEGER DEFAULT 0,
    purchased_number INTEGER DEFAULT 0,
    preparation_time INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    restaurant_id UUID REFERENCES restaurants(id) ON DELETE CASCADE
);
CREATE INDEX idx_foods_category ON foods(category_id);
CREATE INDEX idx_foods_restaurant ON foods(restaurant_id);
CREATE INDEX idx_foods_status ON foods(status);

-- 13. CONVERSATIONS
CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    last_message TEXT,
    last_message_at TIMESTAMP,
    is_blocked BOOLEAN DEFAULT FALSE,
    blocked_by VARCHAR(28),
    conversation_type conversation_type DEFAULT 'customer_shop',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    participant1_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    participant2_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    order_id UUID, -- Will be referenced later
    restaurant_id UUID REFERENCES restaurants(id) ON DELETE SET NULL
);
CREATE INDEX idx_conversations_p1 ON conversations(participant1_id);
CREATE INDEX idx_conversations_p2 ON conversations(participant2_id);

-- 14. SHIPPING_DETAILS
CREATE TABLE shipping_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status shipping_status DEFAULT 'PENDING',
    estimated_delivery_time TIMESTAMP,
    actual_delivery_time TIMESTAMP,
    tracking_number VARCHAR(100),
    shipper_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    order_id UUID -- Will be referenced later
);
CREATE INDEX idx_shipping_shipper ON shipping_details(shipper_id);
CREATE INDEX idx_shipping_status ON shipping_details(status);

-- ==================== MIGRATION LEVEL 5: Depends on Level 4 ====================

-- 15. ORDERS
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    total DECIMAL(12,2),
    note TEXT,
    date DATE,
    status order_status DEFAULT 'pending',
    payment_method VARCHAR(50),
    payment_date VARCHAR(50),
    is_paid BOOLEAN DEFAULT FALSE,
    delivery_distance FLOAT,
    estimated_delivery_time INTEGER,
    delivery_type delivery_type DEFAULT 'asap',
    requested_delivery_time VARCHAR(50),
    shipping_fee INTEGER,
    shipper_earnings INTEGER,
    shipper_commission_rate FLOAT DEFAULT 0.8,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    user_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    restaurant_id UUID REFERENCES restaurants(id) ON DELETE SET NULL,
    address_id UUID REFERENCES addresses(id) ON DELETE SET NULL,
    promotion_id UUID REFERENCES promotions(id) ON DELETE SET NULL,
    shipping_detail_id UUID REFERENCES shipping_details(id) ON DELETE SET NULL
);
CREATE INDEX idx_orders_user ON orders(user_id);
CREATE INDEX idx_orders_restaurant ON orders(restaurant_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_created ON orders(created_at);
CREATE INDEX idx_orders_user_status ON orders(user_id, status);

-- Add circular FK references after orders table is created
ALTER TABLE shipping_details ADD CONSTRAINT fk_shipping_order 
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE;
ALTER TABLE conversations ADD CONSTRAINT fk_conversation_order 
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE SET NULL;

-- 16. TOPPINGS
CREATE TABLE toppings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    price DECIMAL(10,2) DEFAULT 0,
    is_available BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    food_id UUID REFERENCES foods(id) ON DELETE CASCADE
);
CREATE INDEX idx_toppings_food ON toppings(food_id);

-- 17. REVIEWS
CREATE TABLE reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    image VARCHAR(500),
    comment TEXT,
    rating DECIMAL(2,1) NOT NULL CHECK (rating >= 0 AND rating <= 5),
    type review_type,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    user_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    food_id UUID REFERENCES foods(id) ON DELETE CASCADE,
    shipper_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_reviews_food ON reviews(food_id);
CREATE INDEX idx_reviews_user ON reviews(user_id);
CREATE INDEX idx_reviews_shipper ON reviews(shipper_id);

-- ==================== MIGRATION LEVEL 6: Depends on Level 5 ====================

-- 18. ORDER_DETAILS
CREATE TABLE order_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    varity VARCHAR(255),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    price DECIMAL(10,2) NOT NULL CHECK (price >= 0),
    note TEXT,
    topping_total DECIMAL(10,2) DEFAULT 0,
    selected_toppings JSONB,
    order_id UUID REFERENCES orders(id) ON DELETE CASCADE,
    food_id UUID REFERENCES foods(id) ON DELETE SET NULL
);
CREATE INDEX idx_order_details_order ON order_details(order_id);
CREATE INDEX idx_order_details_food ON order_details(food_id);

-- 19. CHECKOUTS
CREATE TABLE checkouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    amount DECIMAL(10,2) NOT NULL CHECK (amount >= 0),
    payment_method VARCHAR(50) NOT NULL,
    payment_intent_id UUID,
    payment_url TEXT,
    status checkout_status DEFAULT 'PENDING',
    payment_details JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    user_id VARCHAR(28) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id UUID REFERENCES orders(id) ON DELETE SET NULL
);
CREATE INDEX idx_checkouts_user ON checkouts(user_id);
CREATE INDEX idx_checkouts_order ON checkouts(order_id);
CREATE INDEX idx_checkouts_status ON checkouts(status);

-- 20. PENDING_SHIPPER_ASSIGNMENTS
CREATE TABLE pending_shipper_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    priority INTEGER DEFAULT 1,
    attempt_count INTEGER DEFAULT 0,
    last_attempt_at TIMESTAMP,
    next_attempt_at TIMESTAMP,
    notes TEXT,
    is_sent_to_shipper BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    order_id UUID REFERENCES orders(id) ON DELETE CASCADE
);
CREATE INDEX idx_pending_assignments_order ON pending_shipper_assignments(order_id);
CREATE INDEX idx_pending_assignments_next ON pending_shipper_assignments(next_attempt_at) 
    WHERE is_sent_to_shipper = FALSE;

-- 21. MESSAGES
CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content TEXT NOT NULL,
    message_type VARCHAR(20) DEFAULT 'text',
    attachment_url TEXT,
    attachment_type VARCHAR(50),
    is_read BOOLEAN DEFAULT FALSE,
    read_at TIMESTAMP,
    is_edited BOOLEAN DEFAULT FALSE,
    edited_at TIMESTAMP,
    is_deleted BOOLEAN DEFAULT FALSE,
    deleted_at TIMESTAMP,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sender_id VARCHAR(28) REFERENCES users(id) ON DELETE SET NULL,
    reply_to_message_id UUID REFERENCES messages(id) ON DELETE SET NULL
);
CREATE INDEX idx_messages_conversation ON messages(conversation_id);
CREATE INDEX idx_messages_sender ON messages(sender_id);
CREATE INDEX idx_messages_created ON messages(created_at);
CREATE INDEX idx_messages_unread ON messages(conversation_id, is_read) WHERE is_read = FALSE;

-- ==================== SEED DATA ====================

-- Insert default roles
INSERT INTO roles (name, display_name, description, is_system) VALUES
    ('super_admin', 'Super Administrator', 'Full system access', TRUE),
    ('administrator', 'Administrator', 'System administration', TRUE),
    ('user', 'User', 'Regular user', TRUE),
    ('shop_owner', 'Shop Owner', 'Restaurant owner', TRUE),
    ('shipper', 'Shipper', 'Delivery person', TRUE);

-- Insert default system constraints
INSERT INTO system_constraints (id) VALUES (1);

-- ==================== TRIGGERS ====================

-- Auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply trigger to tables with updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_roles_updated_at BEFORE UPDATE ON roles
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_permissions_updated_at BEFORE UPDATE ON permissions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_categories_updated_at BEFORE UPDATE ON categories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_foods_updated_at BEFORE UPDATE ON foods
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_restaurants_updated_at BEFORE UPDATE ON restaurants
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_orders_updated_at BEFORE UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_checkouts_updated_at BEFORE UPDATE ON checkouts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_toppings_updated_at BEFORE UPDATE ON toppings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_conversations_updated_at BEFORE UPDATE ON conversations
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_messages_updated_at BEFORE UPDATE ON messages
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_promotions_updated_at BEFORE UPDATE ON promotions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_system_constraints_updated_at BEFORE UPDATE ON system_constraints
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==================== END OF SCHEMA ====================
