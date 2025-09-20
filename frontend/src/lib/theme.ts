// Theme system for Photo Squirrel
export interface ThemeColors {
  // Primary colors
  primary: {
    50: string;
    100: string;
    200: string;
    300: string;
    400: string;
    500: string;
    600: string;
    700: string;
    800: string;
    900: string;
  };

  // Surface colors
  surface: {
    background: string;
    1: string;
    2: string;
    3: string;
    100: string;
    200: string;
    300: string;
  };

  // Text colors
  text: {
    primary: string;
    secondary: string;
    tertiary: string;
    inverse: string;
  };

  // Status colors
  success: {
    50: string;
    500: string;
    600: string;
  };

  warning: {
    50: string;
    500: string;
    600: string;
  };

  error: {
    50: string;
    500: string;
    600: string;
  };

  info: {
    50: string;
    500: string;
    600: string;
  };
}

export interface Theme {
  name: string;
  displayName: string;
  colors: ThemeColors;
  shadows: {
    sm: string;
    md: string;
    lg: string;
    xl: string;
  };
  borderRadius: {
    sm: string;
    md: string;
    lg: string;
    xl: string;
  };
  typography: {
    fontFamily: {
      sans: string;
      mono: string;
    };
    fontSize: {
      xs: string;
      sm: string;
      base: string;
      lg: string;
      xl: string;
      '2xl': string;
    };
  };
}

// Light theme
export const lightTheme: Theme = {
  name: 'light',
  displayName: 'Light Mode',
  colors: {
    primary: {
      50: '#eff6ff',
      100: '#dbeafe',
      200: '#bfdbfe',
      300: '#93c5fd',
      400: '#60a5fa',
      500: '#3b82f6',
      600: '#2563eb',
      700: '#1d4ed8',
      800: '#1e40af',
      900: '#1e3a8a',
    },
    surface: {
      background: '#ffffff',
      1: '#f8fafc',
      2: '#f1f5f9',
      3: '#e2e8f0',
      100: '#f1f5f9',
      200: '#e2e8f0',
      300: '#cbd5e1',
    },
    text: {
      primary: '#0f172a',
      secondary: '#475569',
      tertiary: '#64748b',
      inverse: '#ffffff',
    },
    success: {
      50: '#f0fdf4',
      500: '#22c55e',
      600: '#16a34a',
    },
    warning: {
      50: '#fffbeb',
      500: '#f59e0b',
      600: '#d97706',
    },
    error: {
      50: '#fef2f2',
      500: '#ef4444',
      600: '#dc2626',
    },
    info: {
      50: '#eff6ff',
      500: '#3b82f6',
      600: '#2563eb',
    },
  },
  shadows: {
    sm: '0 1px 2px 0 rgb(0 0 0 / 0.05)',
    md: '0 4px 6px -1px rgb(0 0 0 / 0.1), 0 2px 4px -2px rgb(0 0 0 / 0.1)',
    lg: '0 10px 15px -3px rgb(0 0 0 / 0.1), 0 4px 6px -4px rgb(0 0 0 / 0.1)',
    xl: '0 20px 25px -5px rgb(0 0 0 / 0.1), 0 8px 10px -6px rgb(0 0 0 / 0.1)',
  },
  borderRadius: {
    sm: '0.125rem',
    md: '0.375rem',
    lg: '0.5rem',
    xl: '0.75rem',
  },
  typography: {
    fontFamily: {
      sans: 'ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans", sans-serif',
      mono: 'ui-monospace, SFMono-Regular, "SF Mono", Consolas, "Liberation Mono", Menlo, monospace',
    },
    fontSize: {
      xs: '0.75rem',
      sm: '0.875rem',
      base: '1rem',
      lg: '1.125rem',
      xl: '1.25rem',
      '2xl': '1.5rem',
    },
  },
};

// Dark theme
export const darkTheme: Theme = {
  name: 'dark',
  displayName: 'Dark Mode',
  colors: {
    primary: {
      50: '#1e3a8a',
      100: '#1e40af',
      200: '#1d4ed8',
      300: '#2563eb',
      400: '#3b82f6',
      500: '#60a5fa',
      600: '#93c5fd',
      700: '#bfdbfe',
      800: '#dbeafe',
      900: '#eff6ff',
    },
    surface: {
      background: '#0f172a',
      1: '#1e293b',
      2: '#334155',
      3: '#475569',
      100: '#1e293b',
      200: '#334155',
      300: '#475569',
    },
    text: {
      primary: '#f8fafc',
      secondary: '#cbd5e1',
      tertiary: '#94a3b8',
      inverse: '#0f172a',
    },
    success: {
      50: '#052e16',
      500: '#22c55e',
      600: '#16a34a',
    },
    warning: {
      50: '#1c1917',
      500: '#f59e0b',
      600: '#d97706',
    },
    error: {
      50: '#1f1415',
      500: '#ef4444',
      600: '#dc2626',
    },
    info: {
      50: '#0c1427',
      500: '#3b82f6',
      600: '#2563eb',
    },
  },
  shadows: {
    sm: '0 1px 2px 0 rgb(0 0 0 / 0.25)',
    md: '0 4px 6px -1px rgb(0 0 0 / 0.25), 0 2px 4px -2px rgb(0 0 0 / 0.25)',
    lg: '0 10px 15px -3px rgb(0 0 0 / 0.25), 0 4px 6px -4px rgb(0 0 0 / 0.25)',
    xl: '0 20px 25px -5px rgb(0 0 0 / 0.25), 0 8px 10px -6px rgb(0 0 0 / 0.25)',
  },
  borderRadius: {
    sm: '0.125rem',
    md: '0.375rem',
    lg: '0.5rem',
    xl: '0.75rem',
  },
  typography: {
    fontFamily: {
      sans: 'ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans", sans-serif',
      mono: 'ui-monospace, SFMono-Regular, "SF Mono", Consolas, "Liberation Mono", Menlo, monospace',
    },
    fontSize: {
      xs: '0.75rem',
      sm: '0.875rem',
      base: '1rem',
      lg: '1.125rem',
      xl: '1.25rem',
      '2xl': '1.5rem',
    },
  },
};

// High contrast theme
export const highContrastTheme: Theme = {
  name: 'high-contrast',
  displayName: 'High Contrast',
  colors: {
    primary: {
      50: '#ffffff',
      100: '#ffffff',
      200: '#ffffff',
      300: '#ffffff',
      400: '#ffffff',
      500: '#ffffff',
      600: '#ffffff',
      700: '#ffffff',
      800: '#ffffff',
      900: '#ffffff',
    },
    surface: {
      background: '#000000',
      1: '#000000',
      2: '#000000',
      3: '#000000',
      100: '#000000',
      200: '#333333',
      300: '#666666',
    },
    text: {
      primary: '#ffffff',
      secondary: '#ffffff',
      tertiary: '#ffffff',
      inverse: '#000000',
    },
    success: {
      50: '#000000',
      500: '#00ff00',
      600: '#00cc00',
    },
    warning: {
      50: '#000000',
      500: '#ffff00',
      600: '#cccc00',
    },
    error: {
      50: '#000000',
      500: '#ff0000',
      600: '#cc0000',
    },
    info: {
      50: '#000000',
      500: '#0000ff',
      600: '#0000cc',
    },
  },
  shadows: {
    sm: '0 0 0 1px #ffffff',
    md: '0 0 0 2px #ffffff',
    lg: '0 0 0 3px #ffffff',
    xl: '0 0 0 4px #ffffff',
  },
  borderRadius: {
    sm: '0rem',
    md: '0rem',
    lg: '0rem',
    xl: '0rem',
  },
  typography: {
    fontFamily: {
      sans: 'ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans", sans-serif',
      mono: 'ui-monospace, SFMono-Regular, "SF Mono", Consolas, "Liberation Mono", Menlo, monospace',
    },
    fontSize: {
      xs: '0.875rem',
      sm: '1rem',
      base: '1.125rem',
      lg: '1.25rem',
      xl: '1.5rem',
      '2xl': '1.75rem',
    },
  },
};

export const themes = {
  light: lightTheme,
  dark: darkTheme,
  'high-contrast': highContrastTheme,
};

export type ThemeName = keyof typeof themes;

// Theme store
import { writable } from 'svelte/store';

function createThemeStore() {
  const { subscribe, set, update } = writable<ThemeName>('light');

  return {
    subscribe,
    setTheme: (theme: ThemeName) => {
      set(theme);
      applyTheme(themes[theme]);
      localStorage.setItem('photo-squirrel-theme', theme);
    },
    init: () => {
      // Check system preference
      const systemPrefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
      const savedTheme = localStorage.getItem('photo-squirrel-theme') as ThemeName;

      const initialTheme = savedTheme || (systemPrefersDark ? 'dark' : 'light');
      set(initialTheme);
      applyTheme(themes[initialTheme]);

      // Listen for system theme changes
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
        if (!savedTheme) {
          const newTheme = e.matches ? 'dark' : 'light';
          set(newTheme);
          applyTheme(themes[newTheme]);
        }
      });
    },
  };
}

export const themeStore = createThemeStore();

// Apply theme to CSS custom properties
function applyTheme(theme: Theme) {
  const root = document.documentElement;

  // Apply colors
  Object.entries(theme.colors.primary).forEach(([key, value]) => {
    root.style.setProperty(`--primary-${key}`, value);
  });

  Object.entries(theme.colors.surface).forEach(([key, value]) => {
    root.style.setProperty(`--surface-${key}`, value);
  });

  Object.entries(theme.colors.text).forEach(([key, value]) => {
    root.style.setProperty(`--text-${key}`, value);
  });

  ['success', 'warning', 'error', 'info'].forEach(status => {
    Object.entries(theme.colors[status as keyof typeof theme.colors]).forEach(([key, value]) => {
      root.style.setProperty(`--${status}-${key}`, value);
    });
  });

  // Apply shadows
  Object.entries(theme.shadows).forEach(([key, value]) => {
    root.style.setProperty(`--shadow-${key}`, value);
  });

  // Apply border radius
  Object.entries(theme.borderRadius).forEach(([key, value]) => {
    root.style.setProperty(`--radius-${key}`, value);
  });

  // Apply typography
  Object.entries(theme.typography.fontFamily).forEach(([key, value]) => {
    root.style.setProperty(`--font-${key}`, value);
  });

  Object.entries(theme.typography.fontSize).forEach(([key, value]) => {
    root.style.setProperty(`--text-${key}`, value);
  });

  // Set color scheme for browser elements
  root.style.setProperty('color-scheme', theme.name === 'dark' ? 'dark' : 'light');

  // Update meta theme-color
  const metaThemeColor = document.querySelector('meta[name="theme-color"]');
  if (metaThemeColor) {
    metaThemeColor.setAttribute('content', theme.colors.surface.background);
  }
}

// Utility functions for theme-aware styles
export function getThemeColor(path: string, theme: Theme = lightTheme): string {
  const keys = path.split('.');
  let value: any = theme.colors;

  for (const key of keys) {
    value = value[key];
    if (value === undefined) return '';
  }

  return value;
}

// Motion preferences
export function createMotionStore() {
  const { subscribe, set } = writable(true);

  return {
    subscribe,
    init: () => {
      const prefersReducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      set(!prefersReducedMotion);

      window.matchMedia('(prefers-reduced-motion: reduce)').addEventListener('change', (e) => {
        set(!e.matches);
      });
    },
    toggle: () => {
      update(value => !value);
    },
  };
}

export const motionStore = createMotionStore();

// Accessibility helpers
export interface AccessibilityPreferences {
  reducedMotion: boolean;
  highContrast: boolean;
  largeText: boolean;
  screenReader: boolean;
}

export function createA11yStore() {
  const { subscribe, set, update } = writable<AccessibilityPreferences>({
    reducedMotion: false,
    highContrast: false,
    largeText: false,
    screenReader: false,
  });

  return {
    subscribe,
    init: () => {
      const prefersReducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
      const prefersHighContrast = window.matchMedia('(prefers-contrast: high)').matches;

      update(prefs => ({
        ...prefs,
        reducedMotion: prefersReducedMotion,
        highContrast: prefersHighContrast,
      }));

      // Apply CSS classes based on preferences
      const root = document.documentElement;
      if (prefersReducedMotion) root.classList.add('reduced-motion');
      if (prefersHighContrast) root.classList.add('high-contrast');
    },
    updatePreference: (key: keyof AccessibilityPreferences, value: boolean) => {
      update(prefs => ({ ...prefs, [key]: value }));

      const root = document.documentElement;
      root.classList.toggle(key.replace(/([A-Z])/g, '-$1').toLowerCase(), value);
    },
  };
}

export const a11yStore = createA11yStore();