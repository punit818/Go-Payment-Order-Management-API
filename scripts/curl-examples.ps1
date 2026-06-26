$base = "http://localhost:8080"

$token = (Invoke-RestMethod -Method Post "$base/register" -ContentType "application/json" -Body '{
  "name": "Admin",
  "email": "admin@example.com",
  "password": "secret123"
}').token

$headers = @{ Authorization = "Bearer $token" }

Invoke-RestMethod -Method Post "$base/products" -Headers $headers -ContentType "application/json" -Body '{
  "name": "iPhone 16",
  "price": 80000,
  "stock": 50
}'

Invoke-RestMethod -Method Get "$base/products" -Headers $headers

Invoke-RestMethod -Method Post "$base/orders" -Headers $headers -ContentType "application/json" -Body '{
  "product_id": 1,
  "quantity": 2
}'
