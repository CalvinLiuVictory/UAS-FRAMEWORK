import { describe, expect, it } from "vitest";
import { createNotification } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Notification", () => {
  it("notify, list terbaru dulu, dan unreadCount", async () => {
    let t = 0;
    const n = createNotification({ now: () => new Date(2026, 0, 1, 0, 0, t++) });
    await rej(n.notify(" ", "ORDER_PLACED"), "INVALID");
    const a = await n.notify("u1", "ORDER_PLACED", "o1");
    const b = await n.notify("u1", "PAYMENT_CONFIRMED", "o1");
    await n.notify("u2", "ORDER_READY", "o2");
    expect((await n.list("u1")).map((x) => x.id)).toEqual([b, a]);
    expect((await n.list("u1", 1)).length).toBe(1);
    expect(await n.unreadCount("u1")).toBe(2);
  });
  it("markRead hanya untuk pemilik dan markAllRead", async () => {
    const n = createNotification();
    const a = await n.notify("u1", "ORDER_PLACED");
    await n.notify("u1", "ORDER_READY");
    await rej(n.markRead(a, "u2"), "NOT_FOUND");
    await rej(n.markRead("zz", "u1"), "NOT_FOUND");
    await n.markRead(a, "u1");
    await n.markRead(a, "u1");
    expect(await n.unreadCount("u1")).toBe(1);
    await n.markAllRead("u1");
    expect(await n.unreadCount("u1")).toBe(0);
  });
  it("removeByUser menghapus milik satu pengguna", async () => {
    const n = createNotification();
    await n.notify("u1", "ORDER_PLACED"); await n.notify("u2", "ORDER_PLACED");
    await n.removeByUser("u1");
    expect(await n.list("u1")).toEqual([]);
    expect((await n.list("u2")).length).toBe(1);
  });
});
