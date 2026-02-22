import type { GlobalThemeOverrides } from 'naive-ui'
import { themeTokens } from './tokens'
import { commonComponentOverrides } from './overrides'

export const lightThemeOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: themeTokens.primaryColor,
    primaryColorHover: themeTokens.primaryColorHover,
    primaryColorPressed: themeTokens.primaryColorPressed,
    primaryColorSuppl: themeTokens.primaryColorSuppl,

    infoColor: themeTokens.infoColor,
    infoColorHover: themeTokens.infoColorHover,
    infoColorPressed: themeTokens.infoColorPressed,
    infoColorSuppl: themeTokens.infoColorSuppl,

    successColor: themeTokens.successColor,
    successColorHover: themeTokens.successColorHover,
    successColorPressed: themeTokens.successColorPressed,
    successColorSuppl: themeTokens.successColorSuppl,

    warningColor: themeTokens.warningColor,
    warningColorHover: themeTokens.warningColorHover,
    warningColorPressed: themeTokens.warningColorPressed,
    warningColorSuppl: themeTokens.warningColorSuppl,

    errorColor: themeTokens.errorColor,
    errorColorHover: themeTokens.errorColorHover,
    errorColorPressed: themeTokens.errorColorPressed,
    errorColorSuppl: themeTokens.errorColorSuppl,

    borderRadiusSmall: themeTokens.borderRadiusSm,
    borderRadius: themeTokens.borderRadiusMd,

    fontSizeSmall: themeTokens.fontSizeSm,
    fontSizeMedium: themeTokens.fontSizeMd,
    fontSizeLarge: themeTokens.fontSizeLg,
    fontSizeHuge: themeTokens.fontSizeXl,
  },
  ...commonComponentOverrides,
}
