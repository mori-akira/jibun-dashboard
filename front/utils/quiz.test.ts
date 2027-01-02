import { describe, expect, it } from "vitest";

import { getCountOptions } from "./quiz";

describe("getCountOptions", () => {
  it("scopeCount が 0 のとき空配列を返す", () => {
    expect(getCountOptions(0)).toEqual([]);
  });

  it("scopeCount が 5 未満のとき scopeCount 自体を返す", () => {
    expect(getCountOptions(3)).toEqual([3]);
    expect(getCountOptions(4)).toEqual([4]);
  });

  it("scopeCount がちょうど 5 のとき [5] を返す", () => {
    expect(getCountOptions(5)).toEqual([5]);
  });

  it("5 刻みのオプションを返す", () => {
    expect(getCountOptions(15)).toEqual([5, 10, 15]);
  });

  it("5 の倍数でない scopeCount は最後に余り分を含む", () => {
    expect(getCountOptions(12)).toEqual([5, 10, 12]);
  });
});
