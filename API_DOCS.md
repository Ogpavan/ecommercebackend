# API Documentation (cURL)

Base URL: `http://localhost:8080`

## Auth APIs

### Register User
Creates a new user account. The first registered user becomes `admin`.

```bash
curl --location 'http://localhost:8080/auth/register' \
--header 'Content-Type: application/json' \
--data-raw '{
  "name": "Admin User",
  "email": "admin@example.com",
  "password": "secret123"
}'
```

### Login User
Authenticates user and returns JWT token.

```bash
curl --location 'http://localhost:8080/auth/login' \
--header 'Content-Type: application/json' \
--data-raw '{
  "email": "admin@example.com",
  "password": "secret123"
}'
```

Save token from response:

```bash
TOKEN='PASTE_JWT_TOKEN_HERE'
```

## User APIs

### Get Current User
Returns profile of logged-in user.

```bash
curl --location 'http://localhost:8080/users/me' \
--header "Authorization: Bearer $TOKEN"
```

### List All Users (Admin Only)
Returns all users. Requires JWT with role `admin`.

```bash
curl --location 'http://localhost:8080/users' \
--header "Authorization: Bearer $TOKEN"
```

## Catalog Public APIs

### List Categories
Returns all categories.

```bash
curl --location 'http://localhost:8080/catalog/categories'
```

### List Products By Category Slug
Returns active products for a category slug.

```bash
curl --location 'http://localhost:8080/catalog/categories/electronics/products'
```

### Get Product By Slug
Returns one active product by slug.

```bash
curl --location 'http://localhost:8080/catalog/products/wireless-mouse'
```

### Search/List Products With Pagination
Search by name + pagination. Defaults: `page=1`, `limit=10`; max `limit=50`.

```bash
curl --location 'http://localhost:8080/catalog/products?search=mouse&page=1&limit=10'
```

## Admin Category APIs

### Create Category
Creates category. `slug` is auto-generated from `name`.

```bash
curl --location 'http://localhost:8080/admin/categories' \
--header 'Content-Type: application/json' \
--header "Authorization: Bearer $TOKEN" \
--data-raw '{
  "name": "Electronics",
  "parent_id": null
}'
```

### Update Category
Updates category name/parent. Slug is regenerated from name.

```bash
curl --location --request PUT 'http://localhost:8080/admin/categories/CATEGORY_ID' \
--header 'Content-Type: application/json' \
--header "Authorization: Bearer $TOKEN" \
--data-raw '{
  "name": "Electronics & Gadgets",
  "parent_id": null
}'
```

### Delete Category
Deletes category only if no products exist under it.

```bash
curl --location --request DELETE 'http://localhost:8080/admin/categories/CATEGORY_ID' \
--header "Authorization: Bearer $TOKEN"
```

## Admin Product APIs

### Create Product
Creates product. Slug is auto-generated. Validations: `price > 0`, `stock >= 0`, category must exist.

```bash
curl --location 'http://localhost:8080/admin/products' \
--header 'Content-Type: application/json' \
--header "Authorization: Bearer $TOKEN" \
--data-raw '{
  "name": "Wireless Mouse",
  "description": "Ergonomic mouse",
  "price": 49.99,
  "stock": 25,
  "category_id": "CATEGORY_ID",
  "images": ["https://img.example/mouse.jpg"]
}'
```

### Update Product
Updates product details and active state.

```bash
curl --location --request PUT 'http://localhost:8080/admin/products/PRODUCT_ID' \
--header 'Content-Type: application/json' \
--header "Authorization: Bearer $TOKEN" \
--data-raw '{
  "name": "Wireless Mouse Pro",
  "description": "Updated model",
  "price": 59.99,
  "stock": 20,
  "category_id": "CATEGORY_ID",
  "images": ["https://img.example/mouse-pro.jpg"],
  "is_active": true
}'
```

### Delete Product (Soft Disable)
Disables product by setting `is_active=false`.

```bash
curl --location --request DELETE 'http://localhost:8080/admin/products/PRODUCT_ID' \
--header "Authorization: Bearer $TOKEN"
```

## Health API

### Health Check
Returns service status.

```bash
curl --location 'http://localhost:8080/health'
```

## Notes

- Admin-only endpoints need JWT token with role `admin`.
- If you get `"admin only"`, check `user.role` in login response.
- A new token is required after any role change.
