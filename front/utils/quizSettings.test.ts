import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { loadQuizSettings, saveQuizSettings } from "./quizSettings";

const KEY = "test-key";

describe("quizSettings", () => {
  let store: Map<string, string>;

  beforeEach(() => {
    store = new Map();
    vi.stubGlobal("localStorage", {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => store.set(k, v),
    });
    vi.spyOn(console, "warn").mockImplementation(() => {});
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("保存した設定を読み込める", () => {
    const settings = {
      tagIds: ["a", "b"],
      direction: "BACK_TO_FRONT" as const,
      statuses: ["INCORRECT" as const],
      questionCount: 20,
    };
    saveQuizSettings(KEY, settings);
    expect(loadQuizSettings(KEY)).toEqual(settings);
  });

  it("未保存のとき空を返す", () => {
    expect(loadQuizSettings(KEY)).toEqual({});
  });

  it("不正な値の項目だけを除く", () => {
    store.set(
      KEY,
      JSON.stringify({
        tagIds: [1],
        direction: "X",
        statuses: ["X"],
        questionCount: 10,
      }),
    );
    expect(loadQuizSettings(KEY)).toEqual({ questionCount: 10 });
  });

  it.each(["{broken", "null", "1"])("壊れた値 %s のとき空を返す", (value) => {
    store.set(KEY, value);
    expect(loadQuizSettings(KEY)).toEqual({});
  });

  it("ローカルストレージが使えなくても例外を投げない", () => {
    const fail = () => {
      throw new Error("denied");
    };
    vi.stubGlobal("localStorage", { getItem: fail, setItem: fail });
    expect(loadQuizSettings(KEY)).toEqual({});
    expect(() => saveQuizSettings(KEY, { questionCount: 5 })).not.toThrow();
  });
});
