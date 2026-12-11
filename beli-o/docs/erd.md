# ERD final (C4)

Dihasilkan dari `prisma/schema.prisma` oleh `scripts/gen-docs.py`; selalu cocok dengan skema yang diimplementasikan.

```mermaid
erDiagram
  User {
    String id PK
    String name
    String email UK
    String passwordHash
    enum role
    DateTime emailVerifiedAt
    DateTime createdAt
  }
  Session {
    String id PK
    String userId
    String token UK
    DateTime expiresAt
  }
  VerificationToken {
    String token PK
    String userId
    DateTime expiresAt
  }
  Product {
    String id PK
    String sellerId
    String title
    String description
    Int priceIdr
    Int stock
    String imageUrl
    enum status
    String takedownReason
    DateTime createdAt
  }
  Category {
    String id PK
    String name UK
  }
  ProductCategory {
    String productId
    String categoryId
  }
  Cart {
    String id PK
    String buyerId UK
    DateTime updatedAt
  }
  CartItem {
    String id PK
    String cartId
    String itemId
    Int quantity
  }
  Order {
    String id PK
    String buyerId
    String sellerId
    enum status
    enum handoverType
    String handoverPointId
    String address
    String note
    enum paymentMethod
    enum paymentStatus
    Int subtotalIdr
    Int serviceFeeIdr
    Int deliveryFeeIdr
    Int totalIdr
    DateTime placedAt
  }
  OrderItem {
    String id PK
    String orderId
    String itemId
    String titleSnapshot
    Int unitPriceIdr
    Int quantity
  }
  HandoverPoint {
    String id PK
    String name
    String description
    Boolean isActive
    String groupId
  }
  Review {
    String id PK
    String purchasedItemId UK
    String productId
    String buyerId
    Int rating
    String comment
    String reply
    DateTime repliedAt
    DateTime createdAt
  }
  Promotion {
    String id PK
    String listingId
    String sellerId
    Boolean smallSeller
    DateTime startsAt
    DateTime endsAt
    enum status
  }
  PromotionSetting {
    Int id PK
    Int totalSlots
    Int smallSellerSharePercent
    DateTime updatedAt
  }
  Preference {
    String userId PK
    Boolean personalizationEnabled
    enum promoNotificationFrequency
    DateTime updatedAt
  }
  SellerVerification {
    String id PK
    String sellerId
    enum status
    String evidenceUrl
    String reviewedBy
    String rejectionReason
    DateTime submittedAt
    DateTime reviewedAt
  }
  VerificationDocument {
    String id PK
    String sellerId
    String contentType
    Bytes data
    DateTime createdAt
  }
  Community {
    String id PK
    String name UK
    String location
    DateTime createdAt
  }
  CommunityDomain {
    String id PK
    String communityId
    String emailDomain UK
  }
  Membership {
    String id PK
    String userId
    String communityId
    DateTime joinedAt
  }
  Notification {
    String id PK
    String userId
    String kind
    String orderId
    DateTime readAt
    DateTime createdAt
  }
  User ||--o{ Session : "user"
  Product ||--o{ ProductCategory : "product"
  Category ||--o{ ProductCategory : "category"
  Cart ||--o{ CartItem : "cart"
  HandoverPoint |o--o{ Order : "handoverPoint"
  Order ||--o{ OrderItem : "order"
  Community ||--o{ CommunityDomain : "community"
  Community ||--o{ Membership : "community"
```

## Kamus data singkat

| Tabel | Kolom |
|---|---|
| User | id, name, email, passwordHash, role, emailVerifiedAt, createdAt |
| Session | id, userId, token, expiresAt |
| VerificationToken | token, userId, expiresAt |
| Product | id, sellerId, title, description, priceIdr, stock, imageUrl, status, takedownReason, createdAt |
| Category | id, name |
| ProductCategory | productId, categoryId |
| Cart | id, buyerId, updatedAt |
| CartItem | id, cartId, itemId, quantity |
| Order | id, buyerId, sellerId, status, handoverType, handoverPointId, address, note, paymentMethod, paymentStatus, subtotalIdr, serviceFeeIdr, deliveryFeeIdr, totalIdr, placedAt |
| OrderItem | id, orderId, itemId, titleSnapshot, unitPriceIdr, quantity |
| HandoverPoint | id, name, description, isActive, groupId |
| Review | id, purchasedItemId, productId, buyerId, rating, comment, reply, repliedAt, createdAt |
| Promotion | id, listingId, sellerId, smallSeller, startsAt, endsAt, status |
| PromotionSetting | id, totalSlots, smallSellerSharePercent, updatedAt |
| Preference | userId, personalizationEnabled, promoNotificationFrequency, updatedAt |
| SellerVerification | id, sellerId, status, evidenceUrl, reviewedBy, rejectionReason, submittedAt, reviewedAt |
| VerificationDocument | id, sellerId, contentType, data, createdAt |
| Community | id, name, location, createdAt |
| CommunityDomain | id, communityId, emailDomain |
| Membership | id, userId, communityId, joinedAt |
| Notification | id, userId, kind, orderId, readAt, createdAt |
