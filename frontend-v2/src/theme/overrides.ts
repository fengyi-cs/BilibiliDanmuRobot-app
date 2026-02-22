import type { GlobalThemeOverrides } from 'naive-ui'
import { themeTokens } from './tokens'

export const commonComponentOverrides: GlobalThemeOverrides = {
  Button: {
    borderRadiusTiny: themeTokens.borderRadiusSm,
    borderRadiusSmall: themeTokens.borderRadiusSm,
    borderRadiusMedium: themeTokens.borderRadiusMd,
    borderRadiusLarge: themeTokens.borderRadiusLg,
    paddingTiny: `0 ${themeTokens.spacingSm}`,
    paddingSmall: `0 ${themeTokens.spacingMd}`,
    paddingMedium: `0 ${themeTokens.spacingLg}`,
    paddingLarge: `0 ${themeTokens.spacingXl}`,
  },
  Card: {
    borderRadius: themeTokens.borderRadiusLg,
    paddingSmall: themeTokens.spacingMd,
    paddingMedium: themeTokens.spacingLg,
    paddingLarge: themeTokens.spacingXl,
    paddingHuge: themeTokens.spacingXl,
    boxShadow: themeTokens.boxShadowSm,
  },
  Menu: {
    borderRadius: themeTokens.borderRadiusMd,
    itemHeight: '40px',
  },
  Input: {
    borderRadius: themeTokens.borderRadiusMd,
    paddingSmall: `0 ${themeTokens.spacingSm}`,
    paddingMedium: `0 ${themeTokens.spacingMd}`,
    paddingLarge: `0 ${themeTokens.spacingLg}`,
  },
}
