# Peta Tabel ke Concept dan Skema Prisma (C4)

Aturan C4: skema diturunkan dari state concept, **setiap tabel milik tepat satu concept**, minimal 8 tabel, minimal satu relasi one-to-many dan satu many-to-many. Skema harus sama dengan ERD B7. Perubahan dicatat di design change log.

## Peta tabel

| # | Tabel | Concept | Dari state B4 | Catatan |
|---|---|---|---|---|
| 1 | User | Authentication | `User` | `role`, `emailVerifiedAt`, `passwordHash` |
| 2 | Session | Authentication | `Session` | Dikelola Auth.js |
| 3 | VerificationToken | Authentication | token verifikasi | **Belum ada di ERD B7**: tambahkan |
| 4 | Product | Product | `products` | |
| 5 | Category | Product | `categories` | |
| 6 | ProductCategory | Product | `productCategories` | Many-to-many Product ↔ Category |
| 7 | Cart | Cart | `carts` | |
| 8 | CartItem | Cart | `cartItems` | One-to-many Cart → CartItem |
| 9 | Order | Order | `orders` | |
| 10 | OrderItem | Order | `orderItems` | One-to-many Order → OrderItem |
| 11 | HandoverPoint | Order | `handoverPoints` | `groupId` merujuk Community lewat ID saja |
| 12 | Review | Review | `reviews` | |
| 13 | Promotion | Promotion | `promotions` | |
| 14 | PromotionSetting | Promotion | `promotionSetting` | Satu baris |
| 15 | Preference | Preference | `preferences` | Kunci: `userId` |
| 16 | SellerVerification | SellerVerification | `verifications` | |
| 17 | Community | Community | `communities` | |
| 18 | CommunityDomain | Community | `domains` | One-to-many Community → CommunityDomain |
| 19 | Membership | Community | `memberships` | Many-to-many User ↔ Community, tetapi `userId` hanya ID |

Total 19 tabel. Relasi satu-ke-banyak dan banyak-ke-banyak yang dibuktikan untuk C4 berada **di dalam satu concept**: Cart → CartItem, Order → OrderItem, dan Product ↔ Category lewat ProductCategory.

## Aturan skema

- Relasi `@relation` Prisma hanya **di dalam** satu concept. Referensi ke concept lain berupa kolom `String` biasa dengan `@@index`, tanpa foreign key, agar concept tetap independen dan modul concept tidak saling mengimpor.
- Integritas lintas concept dijaga sync, termasuk pembersihan saat hapus akun (S23–S28).
- Migrasi disimpan di `prisma/migrations/` dan di-commit. `prisma/seed.ts` membuat data demo realistis: 2 komunitas dengan domain, 1 admin, beberapa seller (satu terverifikasi), 20+ produk di beberapa kategori, titik temu, dan beberapa pesanan.

## Rancangan awal `schema.prisma`

```prisma
// Atribut diambil dari B4 dan B7. Tim memfinalkan setelah starter repo ada.
enum Role {
  BUYER
  SELLER
  ADMIN
}
enum ProductStatus {
  ACTIVE
  ARCHIVED
  TAKEN_DOWN
}
enum OrderStatus {
  PENDING
  ACCEPTED
  READY
  RECEIVED
  CANCELLED
}
enum HandoverType {
  MEETING_POINT
  ADDRESS
}
enum PaymentMethod {
  COD
  TRANSFER_SIM
}
enum PromotionStatus {
  ACTIVE
  CANCELLED
  EXPIRED
}
enum VerificationStatus {
  PENDING
  APPROVED
  REJECTED
}
enum NotifFrequency {
  OFF
  WEEKLY
  EVERY_PROMO
}

// ---- Authentication ----
model User {
  id              String    @id @default(cuid())
  name            String
  email           String    @unique
  passwordHash    String
  role            Role
  emailVerifiedAt DateTime?
  createdAt       DateTime  @default(now())
  sessions        Session[]
}
model Session {
  id String @id @default(cuid())
  userId String
  token String @unique
  expiresAt DateTime
  user User @relation(fields: [userId], references: [id], onDelete: Cascade)
}
model VerificationToken {
  token String @id
  userId String
  expiresAt DateTime
  @@index([userId])
}

// ---- Product ----
model Product {
  id String @id @default(cuid())
  sellerId String
  title String
  description String
  priceIdr Int
  stock Int
  imageUrl String?
  status ProductStatus @default(ACTIVE)
  takedownReason String?
  createdAt DateTime @default(now())
  categories ProductCategory[]
  @@index([sellerId])
  @@index([status])
}
model Category {
  id String @id @default(cuid())
  name String @unique
  products ProductCategory[]
}
model ProductCategory {
  productId String
  categoryId String
  product Product @relation(fields: [productId], references: [id], onDelete: Cascade)
  category Category @relation(fields: [categoryId], references: [id], onDelete: Cascade)
  @@id([productId, categoryId])
}

// ---- Cart ----
model Cart {
  id String @id @default(cuid())
  buyerId String @unique
  updatedAt DateTime @updatedAt
  items CartItem[]
}
model CartItem {
  id String @id @default(cuid())
  cartId String
  itemId String        // ID Product, tanpa FK
  quantity Int
  cart Cart @relation(fields: [cartId], references: [id], onDelete: Cascade)
  @@unique([cartId, itemId])
}

// ---- Order ----
model Order {
  id String @id @default(cuid())
  buyerId String
  sellerId String
  status OrderStatus @default(PENDING)
  handoverType HandoverType
  handoverPointId String?
  address String?
  note String?
  paymentMethod PaymentMethod
  subtotalIdr Int
  serviceFeeIdr Int
  deliveryFeeIdr Int
  totalIdr Int
  placedAt DateTime @default(now())
  items OrderItem[]
  handoverPoint HandoverPoint? @relation(fields: [handoverPointId], references: [id])
  @@index([buyerId])
  @@index([sellerId])
}
model OrderItem {
  id String @id @default(cuid())
  orderId String
  itemId String        // ID Product, tanpa FK
  titleSnapshot String
  unitPriceIdr Int
  quantity Int
  order Order @relation(fields: [orderId], references: [id], onDelete: Cascade)
}
model HandoverPoint {
  id String @id @default(cuid())
  name String
  description String?
  isActive Boolean @default(true)
  groupId String?      // ID Community, tanpa FK
  orders Order[]
  @@index([groupId])
}

// ---- Review ----
model Review {
  id String @id @default(cuid())
  purchasedItemId String @unique   // ID OrderItem
  productId String
  buyerId String
  rating Int
  comment String?
  createdAt DateTime @default(now())
  @@index([productId])
}

// ---- Promotion ----
model Promotion {
  id String @id @default(cuid())
  listingId String
  sellerId String
  smallSeller Boolean
  startsAt DateTime
  endsAt DateTime
  status PromotionStatus @default(ACTIVE)
  @@index([listingId])
  @@index([status])
}
model PromotionSetting {
  id Int @id @default(1)
  totalSlots Int
  smallSellerSharePercent Int
  updatedAt DateTime @updatedAt
}

// ---- Preference ----
model Preference {
  userId String @id
  personalizationEnabled Boolean @default(false)
  promoNotificationFrequency NotifFrequency @default(OFF)
  updatedAt DateTime @updatedAt
}

// ---- SellerVerification ----
model SellerVerification {
  id String @id @default(cuid())
  sellerId String
  status VerificationStatus @default(PENDING)
  evidenceUrl String
  reviewedBy String?
  rejectionReason String?
  submittedAt DateTime @default(now())
  reviewedAt DateTime?
  @@index([sellerId])
}

// ---- Community ----
model Community {
  id String @id @default(cuid())
  name String @unique
  location String
  createdAt DateTime @default(now())
  domains CommunityDomain[]
  memberships Membership[]
}
model CommunityDomain {
  id String @id @default(cuid())
  communityId String
  emailDomain String @unique
  community Community @relation(fields: [communityId], references: [id], onDelete: Cascade)
}
model Membership {
  id String @id @default(cuid())
  userId String        // ID User, tanpa FK
  communityId String
  joinedAt DateTime @default(now())
  community Community @relation(fields: [communityId], references: [id], onDelete: Cascade)
  @@unique([userId, communityId])
}
```

**Catatan:** `Session` dan `VerificationToken` mengikuti adapter Auth.js. Bila starter repo memakai skema Auth.js sendiri (Account, dan lain-lain), sesuaikan dan perbarui ERD serta data dictionary.
