import { describe, expect, it } from "vitest";
import { createNotification } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Notification (klausa requires dan effects)", () => {
  it("notify/requires_user_not_blank", async () => {
    await rej(createNotification().notify("  ", "ORDER_PLACED"), "INVALID");
  });
  it("notify/effects_stores_kind_order_and_unread", async () => {
    const n = createNotification();
    await n.notify("u1", "PAYMENT_REPORTED", "o1");
    const [row] = await n.list("u1");
    expect(row).toMatchObject({ user: "u1", kind: "PAYMENT_REPORTED", orderId: "o1", readAt: null });
  });
  it("list/effects_default_limit_is_30", async () => {
    const n = createNotification();
    for (let i = 0; i < 35; i++) await n.notify("u1", "ORDER_PLACED");
    expect((await n.list("u1")).length).toBe(30);
    expect((await n.list("u1", 5)).length).toBe(5);
  });
  it("markAllRead/effects_only_for_that_user", async () => {
    const n = createNotification();
    await n.notify("u1", "ORDER_PLACED");
    await n.notify("u2", "ORDER_PLACED");
    await n.markAllRead("u1");
    expect(await n.unreadCount("u1")).toBe(0);
    expect(await n.unreadCount("u2")).toBe(1);
  });
});
