/** 購読ID（endpoint の SHA-256 を16進数で表したもの）。API が登録時に付けるIDと同じ値になる。 */
export async function toSubscriptionId(endpoint: string): Promise<string> {
  const hash = await crypto.subtle.digest(
    "SHA-256",
    new TextEncoder().encode(endpoint),
  );
  return Array.from(new Uint8Array(hash), (byte) =>
    byte.toString(16).padStart(2, "0"),
  ).join("");
}
