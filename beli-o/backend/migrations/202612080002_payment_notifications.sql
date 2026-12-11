-- +goose Up
-- CreateEnum
CREATE TYPE "PaymentStatus" AS ENUM ('UNPAID', 'REPORTED', 'CONFIRMED');

-- AlterEnum
ALTER TYPE "PaymentMethod" ADD VALUE 'QRIS_SIM';

-- AlterTable
ALTER TABLE "Order" ADD COLUMN     "paymentStatus" "PaymentStatus" NOT NULL DEFAULT 'UNPAID';

-- CreateTable
CREATE TABLE "Notification" (
    "id" TEXT NOT NULL,
    "userId" TEXT NOT NULL,
    "kind" TEXT NOT NULL,
    "orderId" TEXT,
    "readAt" TIMESTAMP(3),
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "Notification_pkey" PRIMARY KEY ("id")
);

-- CreateIndex
CREATE INDEX "Notification_userId_idx" ON "Notification"("userId");

-- +goose Down
DROP INDEX IF EXISTS "Notification_userId_idx";
DROP TABLE IF EXISTS "Notification";
ALTER TABLE "Order" DROP COLUMN IF EXISTS "paymentStatus";
DROP TYPE IF EXISTS "PaymentStatus";

-- QRIS_SIM tetap ada pada enum PaymentMethod.
-- PostgreSQL tidak mendukung DROP VALUE secara langsung.