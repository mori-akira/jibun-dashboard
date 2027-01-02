/** Vocabulary と Cardbook のクイズで共用する型と処理 */
export type QuizDirection = "FRONT_TO_BACK" | "BACK_TO_FRONT";
export type QuizResult = "CORRECT" | "INCORRECT";

/** 出題数の選択肢。5 問刻みで、最後は対象の全件 */
export function getCountOptions(scopeCount: number): number[] {
  const options: number[] = [];
  for (let i = 5; i <= scopeCount; i += 5) options.push(i);
  if (options.length === 0 && scopeCount > 0) options.push(scopeCount);
  else if (scopeCount % 5 !== 0 && scopeCount > 0) options.push(scopeCount);
  return options;
}
