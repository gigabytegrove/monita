import React from 'react';
import {
    Avatar,
    Box,
    Button,
    ListItemIcon,
    ListItemText,
    Menu,
    MenuItem,
    ToggleButton,
    ToggleButtonGroup,
    Typography,
} from '@mui/material';
import ExitToApp from '@mui/icons-material/ExitToApp';
import InstallDesktop from '@mui/icons-material/InstallDesktop';
import Settings from '@mui/icons-material/Settings';
import {Link} from 'react-router';
import {isThemeKey, ThemeKey} from './theme';

interface BeforeInstallPromptEvent extends Event {
    prompt: () => Promise<void>;
    userChoice: Promise<{outcome: 'accepted' | 'dismissed'; platform: string}>;
}

export interface AccountMenuProps {
    name: string;
    version: string;
    logout: VoidFunction;
    currentTheme: ThemeKey;
    setCurrentTheme: (theme: ThemeKey) => void;
}

const AccountMenu = ({
    name,
    version,
    logout,
    currentTheme,
    setCurrentTheme,
    compact,
}: AccountMenuProps & {compact?: boolean}) => {
    const [anchorEl, setAnchorEl] = React.useState<null | HTMLElement>(null);
    const [installPrompt, setInstallPrompt] = React.useState<BeforeInstallPromptEvent | null>(null);
    const close = () => setAnchorEl(null);

    React.useEffect(() => {
        const onPrompt = (event: Event) => {
            event.preventDefault();
            setInstallPrompt(event as BeforeInstallPromptEvent);
        };
        const onInstalled = () => setInstallPrompt(null);
        window.addEventListener('beforeinstallprompt', onPrompt);
        window.addEventListener('appinstalled', onInstalled);
        return () => {
            window.removeEventListener('beforeinstallprompt', onPrompt);
            window.removeEventListener('appinstalled', onInstalled);
        };
    }, []);

    const install = async () => {
        close();
        if (!installPrompt) return;
        await installPrompt.prompt();
        await installPrompt.userChoice;
        setInstallPrompt(null);
    };

    return (
        <>
            <Button
                id="user-menu-button"
                aria-label="Account menu"
                color="inherit"
                fullWidth={!compact}
                onClick={(event) => setAnchorEl(event.currentTarget)}
                sx={{
                    justifyContent: 'flex-start',
                    gap: 1.25,
                    minWidth: 0,
                    minHeight: 44,
                    px: compact ? 0.75 : 1.5,
                    borderRadius: 3,
                }}>
                <Avatar
                    sx={{
                        width: 30,
                        height: 30,
                        fontSize: '0.85rem',
                        fontWeight: 700,
                        bgcolor: 'primary.main',
                        color: 'primary.contrastText',
                    }}>
                    {name.slice(0, 1).toUpperCase()}
                </Avatar>
                {!compact && (
                    <Typography noWrap sx={{fontWeight: 600}}>
                        {name}
                    </Typography>
                )}
            </Button>
            <Menu
                id="user-menu"
                anchorEl={anchorEl}
                open={Boolean(anchorEl)}
                onClose={close}
                anchorOrigin={{vertical: compact ? 'bottom' : 'top', horizontal: 'left'}}
                transformOrigin={{vertical: compact ? 'top' : 'bottom', horizontal: 'left'}}>
                <Box sx={{px: 2, pt: 1, pb: 1.5}}>
                    <Typography sx={{fontWeight: 700}}>{name}</Typography>
                    <Typography variant="body2" color="textSecondary">
                        Monita {version}
                    </Typography>
                    <ToggleButtonGroup
                        exclusive
                        size="small"
                        aria-label="Appearance"
                        value={currentTheme}
                        onChange={(_, value: string | null) =>
                            isThemeKey(value) && setCurrentTheme(value)
                        }
                        sx={{mt: 1.25}}>
                        <ToggleButton value="light">Light</ToggleButton>
                        <ToggleButton value="dark">Dark</ToggleButton>
                        <ToggleButton value="system">System</ToggleButton>
                    </ToggleButtonGroup>
                </Box>
                {installPrompt && (
                    <MenuItem onClick={() => void install()}>
                        <ListItemIcon>
                            <InstallDesktop fontSize="small" />
                        </ListItemIcon>
                        <ListItemText>Install on this computer</ListItemText>
                    </MenuItem>
                )}
                <MenuItem component={Link} to="/settings" onClick={close}>
                    <ListItemIcon>
                        <Settings fontSize="small" />
                    </ListItemIcon>
                    <ListItemText>Settings</ListItemText>
                </MenuItem>
                <MenuItem
                    id="logout"
                    onClick={() => {
                        close();
                        logout();
                    }}>
                    <ListItemIcon>
                        <ExitToApp fontSize="small" />
                    </ListItemIcon>
                    <ListItemText>Sign out</ListItemText>
                </MenuItem>
            </Menu>
        </>
    );
};

export default AccountMenu;
