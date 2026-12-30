import {
    Box,
    Button,
    CssBaseline,
    Dialog,
    DialogActions,
    DialogContent,
    DialogTitle,
    Paper,
    StyledEngineProvider,
    ThemeProvider,
    Typography,
    useMediaQuery,
} from '@mui/material';
import * as React from 'react';
import {HashRouter, Navigate, Route, Routes} from 'react-router';
import Header from './Header';
import Navigation from './Navigation';
import ScrollUpButton from '../common/ScrollUpButton';
import ElevationForm from '../common/ElevationForm';
import * as config from '../config';
import Home from '../home/Home';
import Connections from '../connections/Connections';
import SetupWizard, {useFirstRunSetup} from '../setup/SetupWizard';
import Applications from '../application/Applications';
import Clients from '../client/Clients';
import Plugins from '../plugin/Plugins';
import Login from '../user/Login';
import Messages from '../message/Messages';
import Settings from '../user/Settings';
import Users from '../user/Users';
import Groups from '../group/Groups';
import Audit from '../audit/Audit';
import Integrations from '../integration/Integrations';
import Automation from '../automation/Automation';
import SystemAdministration from '../admin/SystemAdministration';
import {observer} from 'mobx-react-lite';
import ServerAway from '../common/ServerAway';
import {ConnectionErrorBanner} from '../common/ConnectionErrorBanner';
import {useStores} from '../stores';
import {SnackbarProvider} from 'notistack';
import LoadingSpinner from '../common/LoadingSpinner';
import {createMonitaTheme, isThemeKey, ThemeKey} from './theme';
import DefaultPage from '../common/DefaultPage';

const localStorageThemeKey = 'monita-theme';
const legacyThemeKey = 'monita-theme-legacy';

const Layout = observer(() => {
    const {
        currentUser: {
            loggedIn,
            authenticating,
            user: {name, displayName, admin},
            logout,
            tryReconnect,
            connectionErrorMessage,
            refreshKey,
        },
    } = useStores();

    const [currentTheme, setCurrentThemeState] = React.useState<ThemeKey>(() => {
        const stored =
            window.localStorage.getItem(localStorageThemeKey) ??
            window.localStorage.getItem(legacyThemeKey);
        return isThemeKey(stored) ? stored : 'system';
    });

    const setCurrentTheme = React.useCallback((nextTheme: ThemeKey) => {
        setCurrentThemeState(nextTheme);
        window.localStorage.setItem(localStorageThemeKey, nextTheme);
        window.localStorage.removeItem(legacyThemeKey);
    }, []);
    const prefersDark = useMediaQuery('(prefers-color-scheme: dark)');
    const paletteMode = currentTheme === 'system' ? (prefersDark ? 'dark' : 'light') : currentTheme;
    const theme = React.useMemo(() => createMonitaTheme(paletteMode), [paletteMode]);
    const {version} = config.get('version');
    const [navOpen, setNavOpen] = React.useState(false);
    const desktop = useMediaQuery('(min-width: 900px)');
    const setup = useFirstRunSetup(authenticating, loggedIn);
    // Without an answer it is not known who is signed in, so don't ask for a password.
    const away = loggedIn ? null : connectionErrorMessage;
    const account = {
        name: displayName || name,
        admin,
        version,
        logout,
        currentTheme,
        setCurrentTheme,
    };

    React.useEffect(() => {
        document.documentElement.dataset.theme = paletteMode;
        document.documentElement.style.colorScheme = paletteMode;
    }, [paletteMode]);

    const authed = (children: React.ReactNode) => (
        <RequireAuth loggedIn={loggedIn} authenticating={authenticating}>
            {children}
        </RequireAuth>
    );

    const elevated = (children: React.ReactNode) => <RequireElevation>{children}</RequireElevation>;

    return (
        <StyledEngineProvider injectFirst>
            <ThemeProvider theme={theme}>
                <HashRouter>
                    <CssBaseline />
                    <div key={refreshKey}>
                        {connectionErrorMessage && !away && (
                            <ConnectionErrorBanner
                                height={64}
                                retry={() => tryReconnect()}
                                message={connectionErrorMessage}
                            />
                        )}

                        {away ? (
                            <ServerAway message={away} retry={() => tryReconnect()} />
                        ) : setup.active ? (
                            <SetupWizard
                                onFinish={setup.finish}
                                {...{currentTheme, setCurrentTheme}}
                            />
                        ) : (
                            <>
                                {loggedIn && !desktop && (
                                    <Header {...account} setNavOpen={setNavOpen} />
                                )}

                                <Box
                                    sx={{
                                        display: 'flex',
                                        minHeight: desktop ? '100vh' : 'calc(100vh - 60px)',
                                    }}>
                                    {loggedIn && (
                                        <Navigation
                                            {...account}
                                            desktop={desktop}
                                            navOpen={navOpen}
                                            setNavOpen={setNavOpen}
                                        />
                                    )}

                                    <Box
                                        sx={{
                                            flex: 1,
                                            minWidth: 0,
                                            px: {xs: 2, sm: 3, lg: 4.5},
                                            py: {xs: 2, sm: 3},
                                            backgroundColor: 'background.default',
                                            overflowX: 'hidden',
                                        }}>
                                        <Routes>
                                            <Route
                                                path="/login"
                                                element={
                                                    <Login {...{currentTheme, setCurrentTheme}} />
                                                }
                                            />
                                            <Route path="/" element={authed(<Home />)} />
                                            <Route
                                                path="/messages"
                                                element={authed(<Messages />)}
                                            />
                                            <Route
                                                path="/channels"
                                                element={authed(<Applications />)}
                                            />
                                            <Route
                                                path="/channels/:id"
                                                element={authed(<Messages />)}
                                            />
                                            <Route
                                                path="/messages/:id"
                                                element={authed(<Messages />)}
                                            />
                                            <Route
                                                path="/applications"
                                                element={<Navigate replace to="/channels" />}
                                            />
                                            <Route
                                                path="/connections"
                                                element={authed(<Connections />)}
                                            />
                                            <Route path="/clients" element={authed(<Clients />)} />
                                            <Route
                                                path="/users"
                                                element={authed(elevated(<Users />))}
                                            />
                                            <Route
                                                path="/groups"
                                                element={authed(elevated(<Groups />))}
                                            />
                                            <Route
                                                path="/audit"
                                                element={authed(elevated(<Audit />))}
                                            />
                                            <Route
                                                path="/integrations"
                                                element={authed(elevated(<Integrations />))}
                                            />
                                            <Route
                                                path="/automation"
                                                element={authed(elevated(<Automation />))}
                                            />
                                            <Route
                                                path="/system"
                                                element={authed(elevated(<SystemAdministration />))}
                                            />
                                            <Route
                                                path="/settings"
                                                element={authed(<Settings />)}
                                            />
                                            <Route path="/plugins" element={authed(<Plugins />)} />
                                            <Route
                                                path="/plugins/:id"
                                                element={authed(
                                                    <Lazy
                                                        component={() =>
                                                            import('../plugin/PluginDetailView')
                                                        }
                                                    />
                                                )}
                                            />
                                        </Routes>
                                    </Box>
                                </Box>
                            </>
                        )}

                        {loggedIn && <GlobalReauthenticationDialog />}
                        <ScrollUpButton />
                        <SnackbarProvider
                            maxSnack={3}
                            dense={false}
                            preventDuplicate={false}
                            anchorOrigin={{vertical: 'bottom', horizontal: 'right'}}
                        />
                    </div>
                </HashRouter>
            </ThemeProvider>
        </StyledEngineProvider>
    );
});

const GlobalReauthenticationDialog = observer(() => {
    const {elevateStore} = useStores();

    if (!elevateStore.reauthenticationRequired) {
        return null;
    }

    const close = () => {
        elevateStore.cleanupOidcElevate();
        elevateStore.dismissReauthentication();
    };

    return (
        <Dialog
            open
            onClose={close}
            fullWidth
            maxWidth="sm"
            className="global-reauthentication-dialog">
            <DialogTitle>Re-authentication Required</DialogTitle>
            <DialogContent>
                <Typography color="textSecondary" sx={{mb: 2}}>
                    Your elevated session expired. Confirm your identity to continue.
                </Typography>
                <ElevationForm />
            </DialogContent>
            <DialogActions>
                <Button onClick={close}>Cancel</Button>
            </DialogActions>
        </Dialog>
    );
});

// eslint-disable-next-line
const Lazy = ({component}: {component: () => Promise<{default: React.ComponentType<any>}>}) => {
    const Component = React.lazy(component);

    return (
        <React.Suspense fallback={<LoadingSpinner />}>
            <Component />
        </React.Suspense>
    );
};

const RequireAuth: React.FC<
    React.PropsWithChildren<{loggedIn: boolean; authenticating: boolean}>
> = ({children, authenticating, loggedIn}) => {
    if (authenticating) {
        return <LoadingSpinner />;
    }
    if (!loggedIn) {
        return <Navigate replace={true} to="/login" />;
    }
    return <>{children}</>;
};

export const RequireElevation = observer(({children}: React.PropsWithChildren) => {
    const {elevateStore} = useStores();

    if (elevateStore.elevated) {
        return <>{children}</>;
    }

    return (
        <DefaultPage
            title="Authentication Required"
            description="Confirm your identity before accessing this administrative area."
            maxWidth={520}>
            <Paper variant="outlined" sx={{p: 2.5, borderRadius: 3}}>
                <ElevationForm />
            </Paper>
        </DefaultPage>
    );
});

export default Layout;
