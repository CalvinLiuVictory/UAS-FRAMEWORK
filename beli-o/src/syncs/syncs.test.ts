import { describe, expect, it } from "vitest";
import { createApp } from "./app";
import { domainOf, groupBySeller, mostBoughtCategory } from "./pure";
import { runSyncScenarios } from "./scenarios";

runSyncScenarios("sync (penyimpanan memori)", async () => createApp());

describe("fungsi murni", () => {
  it("domainOf, groupBySeller, mostBoughtCategory", () => {
    expect(domainOf("A@Kampus.AC.id")).toBe("kampus.ac.id");
    expect(domainOf("tanpa-at")).toBe("");
    const mk = (id: string, seller: string, categoryIds: string[]) => ({ id, seller, title: id, description: "", priceIdr: 1, stock: 1, imageUrl: "", status: "ACTIVE" as const, categoryIds, createdAt: new Date() });
    const ps = [mk("a", "s1", ["c2"]), mk("b", "s1", ["c1"]), mk("c", "s2", ["c1"])];
    expect(groupBySeller([{ item: "a", quantity: 1 }, { item: "c", quantity: 2 }, { item: "zz", quantity: 1 }], ps).map((g) => g.seller)).toEqual(["s1", "s2"]);
    expect(mostBoughtCategory([{ item: "a", quantity: 1 }, { item: "b", quantity: 1 }, { item: "c", quantity: 1 }], ps)).toBe("c1");
    expect(mostBoughtCategory([], ps)).toBeUndefined();
  });
});
