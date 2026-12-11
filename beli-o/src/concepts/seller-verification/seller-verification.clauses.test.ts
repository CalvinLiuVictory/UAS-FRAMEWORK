import { describe, expect, it } from "vitest";
import { createSellerVerification } from "./index";

const rej = (p: Promise<unknown>, code?: string) => expect(p).rejects.toMatchObject(code ? { code } : {});

const clock = () => { let t = 0; return () => new Date(2026, 0, 1, 0, 0, t++); };

describe("SellerVerification (klausa requires dan effects)", () => {
  it("submit/requires_evidence_not_blank", async () => {
    await rej(createSellerVerification().submit("s", "  "), "INVALID");
  });
  it("submit/requires_no_pending_or_approved_request", async () => {
    const v = createSellerVerification({ now: clock() });
    const id = await v.submit("s", "http://bukti");
    await rej(v.submit("s", "lagi"), "CONFLICT"); // PENDING
    await v.approve(id, "admin");
    await rej(v.submit("s", "lagi"), "CONFLICT"); // APPROVED
  });
  it("submit/effects_allowed_again_after_rejection", async () => {
    const v = createSellerVerification({ now: clock() });
    const id = await v.submit("s", "http://bukti");
    await v.reject(id, "admin", "buram");
    await v.submit("s", "http://bukti2");
    expect(await v.status("s")).toBe("PENDING");
  });
  it("approve/requires_request_exists_and_pending", async () => {
    const v = createSellerVerification({ now: clock() });
    await rej(v.approve("zz", "admin"), "NOT_FOUND");
    const id = await v.submit("s", "http://bukti");
    await v.approve(id, "admin");
    await rej(v.approve(id, "admin"), "CONFLICT");
  });
  it("approve/effects_records_reviewer", async () => {
    const v = createSellerVerification({ now: clock() });
    const id = await v.submit("s", "http://bukti");
    await v.approve(id, "admin1");
    const [row] = await v.list("APPROVED");
    expect(row).toMatchObject({ id, status: "APPROVED", reviewedBy: "admin1" });
    expect(row.reviewedAt).toBeTruthy();
  });
  it("reject/requires_reason_not_blank_and_pending", async () => {
    const v = createSellerVerification({ now: clock() });
    await rej(v.reject("zz", "admin", "x"), "NOT_FOUND");
    const id = await v.submit("s", "http://bukti");
    await rej(v.reject(id, "admin", "  "), "INVALID");
    await v.reject(id, "admin", "buram");
    await rej(v.reject(id, "admin", "lagi"), "CONFLICT");
    expect((await v.list("REJECTED"))[0]).toMatchObject({ rejectionReason: "buram" });
  });
  it("status/effects_reports_unverified_then_latest_request", async () => {
    const v = createSellerVerification({ now: clock() });
    expect(await v.status("s")).toBe("UNVERIFIED");
    const id = await v.submit("s", "http://bukti");
    expect(await v.status("s")).toBe("PENDING");
    await v.reject(id, "admin", "buram");
    expect(await v.status("s")).toBe("REJECTED");
  });
  it("approvedSellers_list/effects_filter", async () => {
    const v = createSellerVerification({ now: clock() });
    const a = await v.submit("s1", "x");
    await v.submit("s2", "y");
    await v.approve(a, "admin");
    expect(await v.approvedSellers(["s1", "s2", "s3"])).toEqual(["s1"]);
    expect((await v.list("PENDING")).length).toBe(1);
    expect((await v.list()).length).toBe(2);
  });
});
