import { describe, expect, it } from "vitest";
import { createSellerVerification } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

describe("SellerVerification", () => {
  it("ajukan, setujui, tolak, status, daftar", async () => {
    const v = createSellerVerification();
    expect(await v.status("s")).toBe("UNVERIFIED");
    await rej(v.submit("s", " "), "INVALID");
    const id = await v.submit("s", "http://bukti");
    await rej(v.submit("s", "x"), "CONFLICT");
    await rej(v.reject(id, "a", " "), "INVALID");
    await v.reject(id, "a", "buram");
    await rej(v.approve(id, "a"), "CONFLICT");
    await rej(v.approve("zz", "a"), "NOT_FOUND");
    expect(await v.status("s")).toBe("REJECTED");
    const id2 = await v.submit("s", "http://bukti2");
    await v.approve(id2, "a");
    expect(await v.status("s")).toBe("APPROVED");
    expect(await v.approvedSellers(["s", "t"])).toEqual(["s"]);
    expect((await v.list("APPROVED")).length).toBe(1);
    expect((await v.list()).length).toBe(2);
  });

  it("uploadDocument/document/removeBySeller", async () => {
    const v = createSellerVerification();
    const bytes = new Uint8Array([0xff, 0xd8, 0xff, 1]);
    await rej(v.uploadDocument("s", "image/jpeg", new Uint8Array()), "INVALID");
    const a = await v.uploadDocument("s", "image/jpeg", bytes);
    const b = await v.uploadDocument("t", "image/png", bytes);
    expect(await v.document(a)).toMatchObject({ seller: "s", contentType: "image/jpeg", data: bytes });
    await v.removeBySeller("s");
    await rej(v.document(a), "NOT_FOUND");
    expect((await v.document(b)).seller).toBe("t");
  });
});
