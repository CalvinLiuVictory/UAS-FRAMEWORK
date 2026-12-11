import type { PrismaClient } from "@/generated/prisma/client";
import type { Table } from "@/lib/table";
import type { Stores } from "@/syncs/app";
import type { ProductRow } from "@/concepts/product";

type Rec = Record<string, unknown>;
interface Delegate {
  findMany(args?: object): Promise<Rec[]>;
  findUnique(args: object): Promise<Rec | null>;
  create(args: { data: Rec }): Promise<Rec>;
  update(args: { where: object; data: Rec }): Promise<Rec>;
  deleteMany(args: { where: object }): Promise<unknown>;
}
/** Klien biasa atau klien di dalam `$transaction`. */
export type Db = Pick<PrismaClient, "user" | "session" | "verificationToken" | "product" | "category" | "productCategory" | "cart" | "cartItem" | "order" | "notification" | "orderItem" | "handoverPoint" | "review" | "promotion" | "promotionSetting" | "preference" | "sellerVerification" | "verificationDocument" | "community" | "communityDomain" | "membership">;

const n = <T>(v: T | null | undefined): T | undefined => v ?? undefined;
const drop = (o: Rec): Rec => Object.fromEntries(Object.entries(o).filter(([, v]) => v !== undefined));

/** Adaptor Table<T> generik. `toRow` dan `toData` memetakan nama kolom Prisma ke nama baris concept. */
function table<T extends { id: string }>(d: Delegate, key: string, toRow: (r: Rec) => T, toData: (r: Partial<T>) => Rec): Table<T> {
  return {
    all: async () => (await d.findMany()).map(toRow),
    get: async (id) => { const r = await d.findUnique({ where: { [key]: id } }); return r ? toRow(r) : undefined; },
    insert: async (row) => toRow(await d.create({ data: drop(toData(row)) })),
    update: async (id, patch) => toRow(await d.update({ where: { [key]: id }, data: drop(toData(patch)) })),
    remove: async (id) => { await d.deleteMany({ where: { [key]: id } }); },
  };
}

export function prismaStores(db: Db): Stores {
  const D = (x: unknown) => x as Delegate;

  const products: Table<ProductRow> = (() => {
    const d = D(db.product), pc = D(db.productCategory);
    const toRow = (r: Rec): ProductRow => ({
      id: r.id as string, seller: r.sellerId as string, title: r.title as string, description: r.description as string,
      priceIdr: r.priceIdr as number, stock: r.stock as number, imageUrl: (r.imageUrl as string | null) ?? "",
      status: r.status as ProductRow["status"], takedownReason: n(r.takedownReason as string | null),
      categoryIds: ((r.categories as { categoryId: string }[] | undefined) ?? []).map((c) => c.categoryId), createdAt: r.createdAt as Date,
    });
    const data = (p: Partial<ProductRow>): Rec => drop({
      id: p.id, sellerId: p.seller, title: p.title, description: p.description, priceIdr: p.priceIdr, stock: p.stock,
      imageUrl: p.imageUrl, status: p.status, takedownReason: p.takedownReason, createdAt: p.createdAt,
    });
    const setCats = async (id: string, ids: string[]) => {
      await pc.deleteMany({ where: { productId: id } });
      for (const categoryId of ids) await pc.create({ data: { productId: id, categoryId } });
    };
    const include = { categories: true };
    return {
      all: async () => (await d.findMany({ include })).map(toRow),
      get: async (id) => { const r = await d.findUnique({ where: { id }, include }); return r ? toRow(r) : undefined; },
      insert: async (row) => { await d.create({ data: data(row) }); await setCats(row.id, row.categoryIds); return row; },
      update: async (id, patch) => {
        const body = data(patch);
        if (Object.keys(body).length) await d.update({ where: { id }, data: body });
        if (patch.categoryIds) await setCats(id, patch.categoryIds);
        return toRow((await d.findUnique({ where: { id }, include }))!);
      },
      remove: async (id) => { await d.deleteMany({ where: { id } }); },
    };
  })();

  return {
    authentication: {
      users: table(D(db.user), "id",
        (r) => ({ id: r.id as string, name: r.name as string, email: r.email as string, passwordHash: r.passwordHash as string, role: r.role as "BUYER", emailVerifiedAt: n(r.emailVerifiedAt as Date | null), createdAt: r.createdAt as Date }),
        (p) => ({ id: p.id, name: p.name, email: p.email, passwordHash: p.passwordHash, role: p.role, emailVerifiedAt: p.emailVerifiedAt, createdAt: p.createdAt })),
      sessions: table(D(db.session), "id",
        (r) => ({ id: r.id as string, user: r.userId as string, token: r.token as string, expiresAt: r.expiresAt as Date }),
        (p) => ({ id: p.id, userId: p.user, token: p.token, expiresAt: p.expiresAt })),
      // Model VerificationToken memakai `token` sebagai kunci, jadi id baris == token.
      tokens: table(D(db.verificationToken), "token",
        (r) => ({ id: r.token as string, token: r.token as string, userId: r.userId as string, expiresAt: r.expiresAt as Date }),
        (p) => ({ token: p.token, userId: p.userId, expiresAt: p.expiresAt })),
    },
    product: {
      products,
      categories: table(D(db.category), "id", (r) => ({ id: r.id as string, name: r.name as string }), (p) => ({ id: p.id, name: p.name })),
    },
    cart: {
      carts: table(D(db.cart), "id",
        (r) => ({ id: r.id as string, buyer: r.buyerId as string, updatedAt: r.updatedAt as Date }),
        (p) => ({ id: p.id, buyerId: p.buyer })),
      items: table(D(db.cartItem), "id",
        (r) => ({ id: r.id as string, cart: r.cartId as string, item: r.itemId as string, quantity: r.quantity as number }),
        (p) => ({ id: p.id, cartId: p.cart, itemId: p.item, quantity: p.quantity })),
    },
    order: {
      orders: table(D(db.order), "id",
        (r) => ({
          id: r.id as string, buyer: r.buyerId as string, seller: r.sellerId as string, status: r.status as "PENDING", handoverType: r.handoverType as "ADDRESS",
          handoverPoint: n(r.handoverPointId as string | null), address: (r.address as string | null) ?? "", note: (r.note as string | null) ?? "",
          paymentMethod: r.paymentMethod as "COD", paymentStatus: r.paymentStatus as "UNPAID", subtotalIdr: r.subtotalIdr as number, serviceFeeIdr: r.serviceFeeIdr as number,
          deliveryFeeIdr: r.deliveryFeeIdr as number, totalIdr: r.totalIdr as number, placedAt: r.placedAt as Date,
        }),
        (p) => ({
          id: p.id, buyerId: p.buyer, sellerId: p.seller, status: p.status, handoverType: p.handoverType, handoverPointId: p.handoverPoint,
          address: p.address, note: p.note, paymentMethod: p.paymentMethod, paymentStatus: p.paymentStatus, subtotalIdr: p.subtotalIdr, serviceFeeIdr: p.serviceFeeIdr,
          deliveryFeeIdr: p.deliveryFeeIdr, totalIdr: p.totalIdr, placedAt: p.placedAt,
        })),
      items: table(D(db.orderItem), "id",
        (r) => ({ id: r.id as string, order: r.orderId as string, item: r.itemId as string, titleSnapshot: r.titleSnapshot as string, unitPriceIdr: r.unitPriceIdr as number, quantity: r.quantity as number }),
        (p) => ({ id: p.id, orderId: p.order, itemId: p.item, titleSnapshot: p.titleSnapshot, unitPriceIdr: p.unitPriceIdr, quantity: p.quantity })),
      points: table(D(db.handoverPoint), "id",
        (r) => ({ id: r.id as string, name: r.name as string, description: (r.description as string | null) ?? "", isActive: r.isActive as boolean, group: n(r.groupId as string | null) }),
        (p) => ({ id: p.id, name: p.name, description: p.description, isActive: p.isActive, groupId: p.group })),
    },
    notification: {
      table: table(D(db.notification), "id",
        (r) => ({ id: r.id as string, user: r.userId as string, kind: r.kind as "ORDER_PLACED", orderId: n(r.orderId as string | null), readAt: (r.readAt as Date | null) ?? null, createdAt: r.createdAt as Date }),
        (p) => ({ id: p.id, userId: p.user, kind: p.kind, orderId: p.orderId, readAt: p.readAt, createdAt: p.createdAt })),
    },
    review: {
      table: table(D(db.review), "id",
        (r) => ({ id: r.id as string, purchasedItem: r.purchasedItemId as string, product: r.productId as string, buyer: r.buyerId as string, rating: r.rating as number, comment: (r.comment as string | null) ?? "", reply: (r.reply as string | null) ?? "", repliedAt: (r.repliedAt as Date | null) ?? null, createdAt: r.createdAt as Date }),
        (p) => ({ id: p.id, purchasedItemId: p.purchasedItem, productId: p.product, buyerId: p.buyer, rating: p.rating, comment: p.comment, reply: p.reply === "" ? null : p.reply, repliedAt: p.repliedAt, createdAt: p.createdAt })),
    },
    promotion: {
      table: table(D(db.promotion), "id",
        (r) => ({ id: r.id as string, listing: r.listingId as string, seller: r.sellerId as string, smallSeller: r.smallSeller as boolean, startsAt: r.startsAt as Date, endsAt: r.endsAt as Date, status: r.status as "ACTIVE" }),
        (p) => ({ id: p.id, listingId: p.listing, sellerId: p.seller, smallSeller: p.smallSeller, startsAt: p.startsAt, endsAt: p.endsAt, status: p.status })),
      settings: {
        load: async () => {
          const r = await D(db.promotionSetting).findUnique({ where: { id: 1 } });
          return r ? { totalSlots: r.totalSlots as number, smallSellerSharePercent: r.smallSellerSharePercent as number, updatedAt: r.updatedAt as Date } : undefined;
        },
        save: async (s) => {
          const data = { totalSlots: s.totalSlots, smallSellerSharePercent: s.smallSellerSharePercent };
          await (db.promotionSetting as unknown as { upsert(a: object): Promise<unknown> }).upsert({ where: { id: 1 }, create: { id: 1, ...data }, update: data });
        },
      },
    },
    preference: {
      table: table(D(db.preference), "userId",
        (r) => ({ id: r.userId as string, personalizationEnabled: r.personalizationEnabled as boolean, promoNotificationFrequency: r.promoNotificationFrequency as "OFF", updatedAt: r.updatedAt as Date }),
        (p) => ({ userId: p.id, personalizationEnabled: p.personalizationEnabled, promoNotificationFrequency: p.promoNotificationFrequency })),
    },
    sellerVerification: {
      table: table(D(db.sellerVerification), "id",
        (r) => ({
          id: r.id as string, seller: r.sellerId as string, status: r.status as "PENDING", evidenceUrl: r.evidenceUrl as string,
          reviewedBy: n(r.reviewedBy as string | null), rejectionReason: n(r.rejectionReason as string | null), submittedAt: r.submittedAt as Date, reviewedAt: n(r.reviewedAt as Date | null),
        }),
        (p) => ({ id: p.id, sellerId: p.seller, status: p.status, evidenceUrl: p.evidenceUrl, reviewedBy: p.reviewedBy, rejectionReason: p.rejectionReason, submittedAt: p.submittedAt, reviewedAt: p.reviewedAt })),
      documents: (() => {
        const d = D(db.verificationDocument);
        const toRow = (r: Rec) => ({ id: r.id as string, seller: r.sellerId as string, contentType: r.contentType as string, data: r.data as Uint8Array, createdAt: r.createdAt as Date });
        const base = table(d, "id", toRow, (p) => ({ id: p.id, sellerId: p.seller, contentType: p.contentType, data: p.data, createdAt: p.createdAt }));
        // all() sengaja tanpa byte gambar (hanya untuk memilih yang dihapus); isi berkas diambil lewat get().
        return { ...base, all: async () => (await d.findMany({ omit: { data: true } })).map(toRow) };
      })(),
    },
    community: {
      communities: table(D(db.community), "id",
        (r) => ({ id: r.id as string, name: r.name as string, location: r.location as string, createdAt: r.createdAt as Date }),
        (p) => ({ id: p.id, name: p.name, location: p.location, createdAt: p.createdAt })),
      domains: table(D(db.communityDomain), "id",
        (r) => ({ id: r.id as string, community: r.communityId as string, emailDomain: r.emailDomain as string }),
        (p) => ({ id: p.id, communityId: p.community, emailDomain: p.emailDomain })),
      memberships: table(D(db.membership), "id",
        (r) => ({ id: r.id as string, user: r.userId as string, community: r.communityId as string, joinedAt: r.joinedAt as Date }),
        (p) => ({ id: p.id, userId: p.user, communityId: p.community, joinedAt: p.joinedAt })),
    },
  };
}
