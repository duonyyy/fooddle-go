# Fooddie-Go Database Schema Analysis

## Phần 1: Danh sách bảng và quan hệ

### 📋 Tổng quan
- **Số bảng**: 17 tables + 1 junction table
- **Số foreign keys**: ~35
- **Quan hệ many-to-many**: 1 (Role ↔ Permission)
- **Số enums**: 10

---

### 🗄️ Danh sách bảng (theo thứ tự migration)

| # | Table | Primary Key | Description |
|---|-------|-------------|-------------|
| 1 | `roles` | UUID | Vai trò người dùng |
| 2 | `permissions` | UUID | Quyền hạn |
| 3 | `role_permissions` | Composite | Junction table N-N |
| 4 | `users` | VARCHAR(28) | Người dùng (Firebase UID) |
| 5 | `addresses` | UUID | Địa chỉ giao hàng |
| 6 | `categories` | UUID | Danh mục món ăn |
| 7 | `promotions` | UUID | Mã giảm giá |
| 8 | `restaurants` | UUID | Nhà hàng |
| 9 | `foods` | UUID | Món ăn |
| 10 | `toppings` | UUID | Topping món ăn |
| 11 | `shipping_details` | UUID | Chi tiết vận chuyển |
| 12 | `orders` | UUID | Đơn hàng |
| 13 | `order_details` | UUID | Chi tiết đơn hàng |
| 14 | `checkouts` | UUID | Thanh toán |
| 15 | `reviews` | UUID | Đánh giá |
| 16 | `conversations` | UUID | Cuộc hội thoại |
| 17 | `messages` | UUID | Tin nhắn |
| 18 | `notifications` | UUID | Thông báo |
| 19 | `pending_shipper_assignments` | UUID | Phân công shipper |
| 20 | `shipper_certificate_infos` | UUID | Chứng chỉ shipper |
| 21 | `system_constraints` | SERIAL | Cấu hình hệ thống |

---

### 🔗 Quan hệ chi tiết

#### **1-1 Relationships**
| Parent | Child | FK Column |
|--------|-------|-----------|
| users | shipper_certificate_infos | user_id |

#### **1-N Relationships**
| Parent (1) | Child (N) | FK Column |
|------------|-----------|-----------|
| roles | users | role_id |
| users | addresses | user_id |
| users | orders | user_id |
| users | checkouts | user_id |
| users | restaurants | owner_id |
| users | reviews | user_id |
| users | shipping_details | shipper_id |
| users | conversations (×2) | participant1_id, participant2_id |
| users | messages | sender_id |
| users | notifications | receive_user |
| categories | foods | category_id |
| restaurants | foods | restaurant_id |
| restaurants | orders | restaurant_id |
| foods | toppings | food_id |
| foods | order_details | food_id |
| foods | reviews | food_id |
| orders | order_details | order_id |
| orders | checkouts | order_id |
| orders | pending_shipper_assignments | order_id |
| orders | shipping_details | order_id |
| conversations | messages | conversation_id |
| promotions | orders | promotion_id |
| addresses | restaurants | address_id |
| shipping_details | orders | shipping_detail_id |

#### **N-N Relationships**
| Table 1 | Table 2 | Junction Table | Keys |
|---------|---------|----------------|------|
| roles | permissions | role_permissions | role_id, permission_id |

---

### 📊 Enums

```sql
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
```

---

## Phần 2: File schema.sql

File DDL PostgreSQL đầy đủ đã được lưu tại: `database/schema.sql`

---

## Phần 3: Nhận xét và gợi ý cải thiện

### ✅ Điểm tốt
- GORM Tags đầy đủ và chính xác
- UUID Generation sử dụng `gen_random_uuid()`
- TableName/BeforeCreate có đầy đủ
- DTOs Create/Update/Response đầy đủ
- ToResponse methods có ở tất cả entities

### ⚠️ Vấn đề cần sửa

| Issue | File | Severity |
|-------|------|----------|
| Circular dependency | orders ↔ shipping_details | Medium |
| Thiếu timestamps | promotions | Low |
| Enum case inconsistent | shipping_status vs order_status | Low |

### 🔧 Gợi ý cải thiện

1. **Thêm Soft Delete** - `DeletedAt gorm.DeletedAt`
2. **Chuẩn hóa Enum Case** - Chọn lowercase hoặc UPPERCASE
3. **Thêm Composite Indexes** - Cho queries phổ biến
4. **Thêm Audit Trail** - `created_by`, `updated_by`

---

### 📋 DTO Review Checklist

| Entity | CreateDTO | UpdateDTO | ResponseDTO | Conversion Methods |
|--------|:---------:|:---------:|:-----------:|:------------------:|
| User | ✅ | ✅ | ✅ | ✅ |
| Address | ✅ | ✅ | ✅ | ✅ |
| Category | ✅ | ✅ | ✅ | ✅ |
| Checkout | ✅ | ❌ | ✅ | ✅ |
| Conversation | ✅ | ❌ | ✅ | ✅ |
| Food | ✅ | ✅ | ✅ | ✅ |
| Message | ✅ | ❌ | ✅ | ✅ |
| Notification | ✅ | ✅ | ✅ | ✅ |
| Order | ✅ | ✅ | ✅ | ✅ |
| OrderDetail | ❌* | ❌ | ✅ | ✅ |
| Permission | ✅ | ✅ | ✅ | ✅ |
| Promotion | ✅ | ✅ | ✅ | ✅ |
| Restaurant | ✅ | ✅ | ✅ | ✅ |
| Review | ✅ | ✅ | ✅ | ✅ |
| Role | ✅ | ✅ | ✅ | ✅ |
| ShipperCertificate | ✅ | ✅ | ✅ | ✅ |
| ShippingDetail | ✅ | ✅ | ✅ | ✅ |
| SystemConstraint | ❌ | ✅ | ❌ | ✅ |
| Topping | ✅ | ✅ | ✅ | ✅ |
| PendingShipperAssignment | ✅ | ❌ | ❌ | ✅ |

*OrderDetail CreateDTO nằm trong order.go dưới dạng nested struct

---

### 🎯 Kết luận

**Models thiết kế tốt** với cấu trúc GORM chuẩn, DTOs đầy đủ cho CRUD operations, và Response DTOs có converter methods.

**Cần cải thiện**: Chuẩn hóa enum naming convention, thêm một số missing UpdateDTOs, soft delete cho data integrity, và composite indexes cho performance.
