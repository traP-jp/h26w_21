import { createVuetify } from "vuetify";
import { aliases, mdi } from "vuetify/iconsets/mdi-svg";
import { ja } from "vuetify/locale";
import "vuetify/styles";

const fieldDefaults = {
  variant: "outlined",
  density: "compact",
  hideDetails: true,
  bgColor: "surface",
  baseColor: "border",
  color: "primary",
} as const;

/** 質問を閉じる操作と、解決済みの表示で共有する緑。 */
const resolvedGreen = "#009456";

export const vuetify = createVuetify({
  locale: {
    locale: "ja",
    messages: { ja },
  },
  icons: {
    defaultSet: "mdi",
    aliases,
    sets: {
      mdi,
    },
  },
  theme: {
    defaultTheme: "trapLight",
    themes: {
      trapLight: {
        dark: false,
        colors: {
          background: "#fffafa",
          surface: "#ffffff",
          "on-background": "#181b20",
          "on-surface": "#181b20",
          primary: "#ff5656",
          "primary-text": "#ff0000",
          "on-primary": "#ffffff",
          secondary: "#4b525c",
          success: resolvedGreen,
          "on-success": "#ffffff",
          subtle: "#f1f3f5",
          "on-subtle": "#4b525c",
          border: "#e1e4e8",
          "border-card": "#d7dbe0",
          "on-border": "#181b20",
          muted: "#606060",
          "primary-soft": "#ffeded",
          "on-primary-soft": "#d63c3c",
          "primary-border": "#ffc2c2",
          heart: "#e11d48",
          tag: "#006dc1",
          star: "#ffa100",
          "answer-count": "#ededed",
          "on-answer-count": "#606060",
          "answer-count-zero": "#ff5c43",
          "on-answer-count-zero": "#ffffff",
          resolved: resolvedGreen,
          "on-resolved": "#ffffff",
          "surface-hover": "#fff4f4",
        },
        variables: {
          "border-color": "#e1e4e8",
          "border-opacity": 1,
          "high-emphasis-opacity": 1,
        },
      },
    },
  },
  defaults: {
    VSelect: fieldDefaults,
    VTextField: fieldDefaults,
    VTextarea: fieldDefaults,
    VChip: {
      rounded: "sm",
    },
    VDivider: {
      color: "border",
    },
    VListItem: {
      rounded: "md",
    },
  },
});
