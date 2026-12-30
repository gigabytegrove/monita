import React from 'react';
import {
    Avatar,
    Box,
    Button,
    ListItemIcon,
    ListItemText,
    Menu,
    MenuItem,
    Typography,
} from '@mui/material';
import ExitToApp from '@mui/icons-material/ExitToApp';
import InstallDesktop from '@mui/icons-material/InstallDesktop';
import Settings from '@mui/icons-material/Settings';
import {Link} from 'react-router';
import AppearancePicker, {AppearanceProps} from './AppearancePicker';
import {useInstallPrompt} from './useInstallPrompt';

export interface AccountMenuProps extends AppearanceProps {
    name: string;
    admin: boolean;
    version: string;
    logout: VoidFunction;
}

const AccountMenu = ({
    name,
    admin,
    version,
    logout,
    currentTheme,
    setCurrentTheme,
    compact,
}: AccountMenuProps & {compact?: boolean}) => {
    const [anchorEl, setAnchorEl] = React.useState<null | HTMLElement>(null);
    const close = () => setAnchorEl(null);

    const install = useInstallPrompt();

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
                        {admin ? 'Administrator' : 'Member'} ·{' '}
                        <Box
                            component="a"
                            href={
                                version.startsWith('master-')
                                    ? `https://github.com/gigabytegrove/monita/commit/${version.replace('master-', '')}`
                                    : 'https://github.com/gigabytegrove/monita/releases'
                            }
                            target="_blank"
                            rel="noreferrer"
                            sx={{color: 'primary.main'}}>
                            Monita {version}
                        </Box>
                    </Typography>
                    <Box sx={{mt: 1.25}}>
                        <AppearancePicker
                            currentTheme={currentTheme}
                            setCurrentTheme={setCurrentTheme}
                        />
                    </Box>
                </Box>
                {install && (
                    <MenuItem
                        onClick={() => {
                            close();
                            void install();
                        }}>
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
