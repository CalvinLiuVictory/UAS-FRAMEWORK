import { describe, expect, it } from "vitest";
import { createCommunity } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Community", () => {
  it("domain, keanggotaan, dan pertanyaan", async () => {
    const c = createCommunity();
    await rej(c.create("", "x"), "INVALID");
    const id = await c.create("Kampus A", "Jakarta");
    await rej(c.create("Kampus A", "Bandung"), "CONFLICT");
    await rej(c.addDomain("zz", "a.ac.id"), "NOT_FOUND");
    await rej(c.addDomain(id, " "), "INVALID");
    await c.addDomain(id, "Kampus.AC.id");
    await rej(c.addDomain(id, "kampus.ac.id"), "CONFLICT");
    expect(await c.matchesDomain("KAMPUS.ac.id")).toBe(true);
    expect(await c.matchesDomain("gmail.com")).toBe(false);
    await rej(c.joinByDomain("u1", "gmail.com"), "NOT_FOUND");
    await c.joinByDomain("u1", "kampus.ac.id");
    await c.joinByDomain("u2", "kampus.ac.id");
    await rej(c.joinByDomain("u1", "kampus.ac.id"), "CONFLICT");
    expect((await c.members(id)).sort()).toEqual(["u1", "u2"]);
    expect((await c.fellowMembers("u1")).sort()).toEqual(["u1", "u2"]);
    expect(await c.fellowMembers("u9")).toEqual([]);
    expect((await c.communityOf("u1")).map((x) => x.name)).toEqual(["Kampus A"]);
    await c.leave("u2", id);
    await rej(c.leave("u2", id), "NOT_FOUND");
    await rej(c.members("zz"), "NOT_FOUND");
    await c.removeUser("u1");
    expect(await c.members(id)).toEqual([]);
  });
});
