import { describe, expect, it } from "vitest";
import { decodeJapaneseText, parseCsv } from "./csv";

describe("parseCsv", () => {
  it("引用符の中のカンマ・改行・二重引用符を値として扱う", () => {
    expect(parseCsv('"a,b","c\r\nd","e""f"\r\n1,,3\n')).toEqual([
      ["a,b", "c\r\nd", 'e"f'],
      ["1", "", "3"],
    ]);
  });

  it("空行と、改行で終わらない最終行も読む", () => {
    expect(parseCsv("a\n\nb,")).toEqual([["a"], [""], ["b", ""]]);
    expect(parseCsv("")).toEqual([]);
  });
});

describe("decodeJapaneseText", () => {
  it("UTF-8（BOM の有無を問わない）を読む", () => {
    const bytes = new TextEncoder().encode("\uFEFF預り");
    expect(decodeJapaneseText(bytes.buffer as ArrayBuffer)).toBe("預り");
  });

  it("UTF-8 でなければ Shift_JIS として読む", () => {
    // 「株式」の Shift_JIS
    const bytes = new Uint8Array([0x8a, 0x94, 0x8e, 0xae]);
    expect(decodeJapaneseText(bytes.buffer)).toBe("株式");
  });
});
