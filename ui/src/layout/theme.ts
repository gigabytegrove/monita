import {alpha, createTheme, PaletteMode} from '@mui/material/styles';

declare module '@mui/material/styles' {
    interface Theme {
        monita: {attention: string; plain: string; warning: string; nav: string};
    }
    interface ThemeOptions {
        monita?: {attention: string; plain: string; warning: string; nav: string};
    }
}

export type ThemeKey = 'dark' | 'light' | 'system';

export const isThemeKey = (value: string | null): value is ThemeKey =>
    value === 'light' || value === 'dark' || value === 'system';

export const createMonitaTheme = (mode: PaletteMode) => {
    const dark = mode === 'dark';
    // Keep the interface anchored in Monita's blue/gray identity. Accent colors
    // support status and hierarchy instead of competing with the primary palette.
    const border = dark ? '#2A3948' : '#D5DEE8';
    const softBorder = dark ? '#202D39' : '#E7EDF3';
    const canvas = dark ? '#0B121A' : '#FFFFFF';
    const paper = dark ? '#111B26' : '#FFFFFF';
    const raised = dark ? '#162331' : '#F8FAFC';

    const base = createTheme({
        palette: {
            mode,
            primary: {
                // The blue in the Monita logo. The lighter step keeps text and icons
                // readable on the dark canvas.
                main: dark ? '#5A93F5' : '#256AEC',
                light: '#8FC2F5',
                dark: '#1D4FB8',
                contrastText: '#FFFFFF',
            },
            secondary: {
                main: '#64748B',
                light: '#94A3B8',
                dark: '#475569',
                contrastText: '#FFFFFF',
            },
            info: {main: '#0F7F93'},
            success: {main: dark ? '#7FD3A8' : '#0F6B47'},
            warning: {main: dark ? '#F0C27A' : '#8A4A12'},
            error: {main: dark ? '#F48E97' : '#A9323D'},
            background: {default: canvas, paper},
            text: dark
                ? {primary: '#EDF3F8', secondary: '#A9B7C7'}
                : {primary: '#111B30', secondary: '#56637C'},
            divider: border,
        },
        shape: {borderRadius: 14},
        typography: {
            fontFamily:
                '"Figtree Variable", ui-sans-serif, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
            h4: {fontWeight: 800, letterSpacing: '-0.025em'},
            h5: {fontWeight: 750, letterSpacing: '-0.018em'},
            h6: {fontWeight: 700, letterSpacing: '-0.01em'},
            subtitle1: {fontWeight: 680},
            button: {textTransform: 'none', fontWeight: 700, letterSpacing: '-0.01em'},
            body2: {lineHeight: 1.55},
            overline: {
                fontWeight: 650,
                letterSpacing: 0,
                textTransform: 'none',
                fontSize: '0.875rem',
                lineHeight: 1.6,
            },
        },
    });

    return createTheme(base, {
        monita: dark
            ? {attention: '#1A2E4C', plain: '#17222E', warning: '#3A2C14', nav: '#0E1721'}
            : {attention: '#DFEAFD', plain: '#EEF2F7', warning: '#FDF0DC', nav: '#F4F7FA'},
        components: {
            MuiCssBaseline: {
                styleOverrides: {
                    html: {
                        backgroundColor: canvas,
                        colorScheme: mode,
                    },
                    body: {
                        backgroundColor: canvas,
                        backgroundImage: 'none',
                        scrollbarColor: dark ? '#425466 transparent' : '#AAB8C6 transparent',
                    },
                    // Pop-ups match the rest of Monita and stay clear of page buttons.
                    '.notistack-MuiContent': {
                        fontFamily: 'inherit !important',
                        borderRadius: '14px !important',
                        maxWidth: 'min(440px, calc(100vw - 32px))',
                        flexWrap: 'nowrap !important',
                    },
                    '.notistack-MuiContent-info, .notistack-MuiContent-default': {
                        backgroundColor: `${dark ? '#EDF3F8' : '#111B30'} !important`,
                        color: `${dark ? '#111B30' : '#FFFFFF'} !important`,
                    },
                    '::selection': {
                        backgroundColor: alpha(base.palette.primary.main, dark ? 0.32 : 0.2),
                    },
                },
            },
            MuiAppBar: {
                styleOverrides: {
                    root: {
                        backgroundImage: 'none',
                        boxShadow: 'none',
                    },
                },
            },
            MuiPaper: {
                styleOverrides: {
                    root: {
                        backgroundImage: 'none',
                    },
                    outlined: {
                        borderColor: border,
                        boxShadow: 'none',
                    },
                },
            },
            MuiButton: {
                defaultProps: {disableElevation: true},
                styleOverrides: {
                    root: {
                        borderRadius: 24,
                        minHeight: 40,
                        paddingInline: 18,
                        '&.MuiButton-contained.MuiButton-colorPrimary:not(.Mui-disabled)': {
                            backgroundColor: '#256AEC',
                            color: '#FFFFFF',
                            '&:hover': {backgroundColor: '#1D4FB8'},
                        },
                    },
                    text: {paddingInline: 10},
                    contained: {
                        boxShadow: 'none',
                    },
                    outlined: {
                        borderColor: border,
                        backgroundColor: alpha(paper, 0.74),
                    },
                },
            },
            MuiIconButton: {
                styleOverrides: {
                    root: {
                        borderRadius: 22,
                    },
                },
            },
            MuiChip: {
                styleOverrides: {
                    root: {
                        borderRadius: 14,
                        fontWeight: 650,
                    },
                },
            },
            MuiOutlinedInput: {
                styleOverrides: {
                    root: {
                        borderRadius: 14,
                        backgroundColor: raised,
                    },
                    notchedOutline: {
                        borderColor: dark ? '#5D7084' : '#8593A6',
                    },
                },
            },
            MuiTableCell: {
                styleOverrides: {
                    root: {borderBottomColor: softBorder},
                    head: {
                        color: base.palette.text.secondary,
                        fontSize: '0.875rem',
                        fontWeight: 600,
                        backgroundColor: 'transparent',
                    },
                },
            },
            MuiDialog: {
                styleOverrides: {
                    paper: {
                        borderRadius: '26px 26px 26px 8px',
                        border: `1px solid ${border}`,
                        boxShadow: dark
                            ? '0 24px 80px rgba(0,0,0,.46)'
                            : '0 24px 80px rgba(31,48,74,.18)',
                    },
                },
            },
            MuiMenu: {
                defaultProps: {elevation: 0},
                styleOverrides: {
                    paper: {
                        border: `1px solid ${border}`,
                        borderRadius: 10,
                        minWidth: 220,
                        boxShadow: dark
                            ? '0 18px 50px rgba(0,0,0,.38)'
                            : '0 18px 50px rgba(31,48,74,.14)',
                    },
                },
            },
            MuiListItemButton: {
                styleOverrides: {
                    root: {
                        borderRadius: 12,
                        '&.Mui-selected': {
                            backgroundColor: alpha(base.palette.primary.main, dark ? 0.16 : 0.09),
                        },
                    },
                },
            },
            MuiTooltip: {
                defaultProps: {arrow: true, enterDelay: 400},
            },
        },
    });
};
