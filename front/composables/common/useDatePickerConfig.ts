import { WeekStart } from "@vuepic/vue-datepicker";
import { computed } from "vue";

import { formatLocalDate } from "~/utils/date";

type DatePickerConfigOptions = {
  autoPosition?: "top" | "bottom";
  textInput?: boolean;
};

export const useDatePickerConfig = (options: DatePickerConfigOptions) => {
  const format = (date: Date) => formatLocalDate(date);

  const config = computed(() => ({
    formats: { input: format },
    timeConfig: { enableTimePicker: false },
    weekStart: WeekStart.Monday,
    teleport: true,
    // 表示方向の指定がないときだけ、空きに応じて上下を切り替える
    floating: {
      placement: options.autoPosition ?? ("bottom" as const),
      flip: !options.autoPosition,
    },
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
