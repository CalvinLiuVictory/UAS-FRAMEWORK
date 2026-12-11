import { describe, expect, it } from "vitest";
import { checkImage, MAX_IMAGE_BYTES } from "./image-check";

const file = (bytes: number[], type: string) => new File([new Uint8Array(bytes)], "x", { type });
const JPG = [0xff, 0xd8, 0xff, 0xe0, 0, 0, 0, 0, 0, 0, 0, 0];
const WEBP = [0x52, 0x49, 0x46, 0x46, 0, 0, 0, 0, 0x57, 0x45, 0x42, 0x50];

describe("checkImage", () => {
  it("menerima JPG dan WebP asli", async () => {
    expect(await checkImage(file(JPG, "image/jpeg"))).toMatchObject({ ext: "jpg" });
    expect(await checkImage(file(WEBP, "image/webp"))).toMatchObject({ ext: "webp" });
  });
  it("menolak bukan berkas, tipe lain, terlalu besar, dan isi yang tidak cocok", async () => {
    expect(await checkImage("teks")).toMatchObject({ status: 400 });
    expect(await checkImage(file(JPG, "application/pdf"))).toMatchObject({ status: 415 });
    expect(await checkImage(new File([new Uint8Array(MAX_IMAGE_BYTES + 1)], "x", { type: "image/png" }))).toMatchObject({ status: 413 });
    expect(await checkImage(file(JPG, "image/png"))).toMatchObject({ status: 415 });
  });
});
