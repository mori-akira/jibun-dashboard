import { describe, expect, it } from "vitest";
import { toSubscriptionId } from "./pushNotification";

describe("toSubscriptionId", () => {
  it("SHA-256 を16進数の小文字64桁で返す", async () => {
    expect(await toSubscriptionId("abc")).toBe(
      "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
    );
  });
});
