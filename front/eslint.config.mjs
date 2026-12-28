import withNuxt from "./.nuxt/eslint.config.mjs";
import pinia from "eslint-plugin-pinia";

export default withNuxt(
  { ignores: ["generated/**"] },
  {
    plugins: { pinia },
    rules: {
      "vue/html-self-closing": "off",
      "vue/multi-word-component-names": "off",
      "vue/no-v-html": "off",
    },
    files: ["**/*.ts", "**/*.vue"],
  },
);
