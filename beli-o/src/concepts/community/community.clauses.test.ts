import { describe, expect, it } from "vitest";
import { createCommunity } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("Community (klausa requires dan effects)", () => {
  it("create/requires_name_and_location_not_blank", async () => {
    const c = createCommunity();
    await rej(c.create(" ", "Jakarta"), "INVALID");
    await rej(c.create("Kampus", " "), "INVALID");
    expect(await c.create("Kampus", "Jakarta")).toBeTruthy();
  });
  it("create/requires_name_unique", async () => {
    const c = createCommunity();
    await c.create("Kampus", "Jakarta");
    await rej(c.create("Kampus", "Bandung"), "CONFLICT");
  });
  it("addDomain/requires_community_exists_and_domain_not_blank", async () => {
    const c = createCommunity();
    await rej(c.addDomain("zz", "a.ac.id"), "NOT_FOUND");
    const id = await c.create("Kampus", "Jakarta");
    await rej(c.addDomain(id, "  "), "INVALID");
  });
  it("addDomain/requires_domain_not_registered_case_insensitive", async () => {
    const c = createCommunity();
    const id = await c.create("Kampus", "Jakarta");
    await c.addDomain(id, "Kampus.AC.id");
    await rej(c.addDomain(id, "kampus.ac.id"), "CONFLICT");
    expect(await c.matchesDomain("KAMPUS.ac.id")).toBe(true);
  });
  it("joinByDomain/requires_known_domain_and_not_already_member", async () => {
    const c = createCommunity();
    const id = await c.create("Kampus", "Jakarta");
    await c.addDomain(id, "kampus.ac.id");
    await rej(c.joinByDomain("u1", "gmail.com"), "NOT_FOUND");
    await c.joinByDomain("u1", "kampus.ac.id");
    await rej(c.joinByDomain("u1", "kampus.ac.id"), "CONFLICT");
    expect(await c.members(id)).toEqual(["u1"]);
  });
  it("leave/requires_membership_and_effects_removes_it", async () => {
    const c = createCommunity();
    const id = await c.create("Kampus", "Jakarta");
    await c.addDomain(id, "kampus.ac.id");
    await rej(c.leave("u1", id), "NOT_FOUND");
    await c.joinByDomain("u1", "kampus.ac.id");
    await c.leave("u1", id);
    expect(await c.members(id)).toEqual([]);
  });
  it("members/requires_community_exists", async () => {
    await rej(createCommunity().members("zz"), "NOT_FOUND");
  });
  it("fellowMembers/effects_only_same_community", async () => {
    const c = createCommunity();
    const a = await c.create("A", "x");
    const b = await c.create("B", "y");
    await c.addDomain(a, "a.id");
    await c.addDomain(b, "b.id");
    await c.joinByDomain("u1", "a.id");
    await c.joinByDomain("u2", "a.id");
    await c.joinByDomain("u3", "b.id");
    expect((await c.fellowMembers("u1")).sort()).toEqual(["u1", "u2"]);
    expect(await c.fellowMembers("u3")).toEqual(["u3"]);
  });
});
