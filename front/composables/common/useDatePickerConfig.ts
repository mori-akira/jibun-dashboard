import { computed } from "vue";

import { formatLocalDate } from "~/utils/date";

type DatePickerConfigOptions = {
  autoPosition?: "top" | "bottom";
  textInput?: boolean;
};

export const useDatePickerConfig = (options: DatePickerConfigOptions) => {
  const format = (date: Date) => formatLocalDate(date);

  const config = computed(() => ({
    enableTimePicker: false,
    teleport: true,
    position: "center" as const,
    autoPosition: options.autoPosition,
    textInput: options.textInput
      ? {
          format: "yyyy-MM-dd",
          enterSubmit: true,
          selectOnFocus: true,
          openMenu: "toggle" as const,
          escClose: true,
        }
      : false,
  }));

  return { format, config };
};
