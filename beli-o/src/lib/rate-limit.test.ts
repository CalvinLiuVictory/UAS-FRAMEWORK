import { beforeEach, describe, expect, it } from "vitest";
import { allow, clientIp, resetRateLimits } from "./rate-limit";

describe("rate-limit", () => {
  beforeEach(resetRateLimits);
  it("mengizinkan sampai batas lalu menolak, dan pulih setelah jendela", () => {
    for (let i = 0; i < 3; i++) expect(allow("k", 3, 1000, 0)).toBe(true);
    expect(allow("k", 3, 1000, 10)).toBe(false);
    expect(allow("k", 3, 1000, 1001)).toBe(true);
  });
  it("kunci berbeda tidak saling mempengaruhi", () => {
    expect(allow("a", 1, 1000, 0)).toBe(true);
    expect(allow("b", 1, 1000, 0)).toBe(true);
    expect(allow("a", 1, 1000, 1)).toBe(false);
  });
  it("clientIp mengambil alamat pertama X-Forwarded-For", () => {
    expect(clientIp(new Request("http://x", { headers: { "x-forwarded-for": "1.2.3.4, 5.6.7.8" } }))).toBe("1.2.3.4");
    expect(clientIp(new Request("http://x"))).toBe("local");
  });
});
