import { execSync } from "node:child_process";
import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { resolve, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = dirname(__filename);
const projectRoot = resolve(__dirname, "..", "..");
const openapiDir = resolve(projectRoot, "openapi");
const e2eDir = resolve(projectRoot, "e2e");
const outputDir = resolve(e2eDir, "generated/api/client");

function run(cmd, options = {}) {
  console.log(`> ${cmd}`);
  execSync(cmd, { stdio: "inherit", ...options });
}

// 前回の生成結果が残らないよう、消してから生成する
rmSync(outputDir, { recursive: true, force: true });

// OpenAPI GeneratorでTSクライアント生成
run(
  [
    "npx --yes @openapitools/openapi-generator-cli@2.21.0 generate",
    "-g typescript-axios",
    "-i openapi.yaml",
    `-o "${outputDir}"`,
    '--additional-properties supportsES6=true,withInterfaces=true',
    "--openapi-generator-ignore-list .gitignore,.npmignore,git_push.sh",
    "--global-property apiDocs=false,modelDocs=false",
  ].join(" "),
  { cwd: openapiDir }
);

// LocaleCodeのaliasをapi.tsに追記
const apiTsPath = resolve(e2eDir, "generated/api/client/api.ts");
let apiTs = readFileSync(apiTsPath, "utf8");
const localeExport = "export type LocaleCode = I18n;";
if (!apiTs.includes(localeExport)) {
  apiTs += `\n${localeExport}\n`;
  writeFileSync(apiTsPath, apiTs);
  console.log("Appended LocaleCode alias to api.ts");
}

// prettierで整形
run('npx --yes prettier@3.10.3 --write "generated/api/client/**/*.{ts,tsx,js,json}"', {
  cwd: e2eDir,
});
