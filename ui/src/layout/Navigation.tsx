import React from 'react';
import {
    Avatar,
    Box,
    Button,
    Collapse,
    Drawer,
    IconButton,
    List,
    ListItemButton,
    ListItemText,
    Stack,
    Tooltip,
    Typography,
} from '@mui/material';
import Add from '@mui/icons-material/Add';
import CampaignOutlined from '@mui/icons-material/CampaignOutlined';
import ChatBubbleOutline from '@mui/icons-material/ChatBubbleOutlineOutlined';
import ExpandLess from '@mui/icons-material/ExpandLess';
import ExpandMore from '@mui/icons-material/ExpandMore';
import NotificationsNone from '@mui/icons-material/NotificationsNone';
import NotificationsOff from '@mui/icons-material/NotificationsOff';
import Public from '@mui/icons-material/Public';
import {Link, useLocation} from 'react-router';
import {observer} from 'mobx-react-lite';
import Logo from '../common/Logo';
import {isChatChannel} from '../application/channelType';
import {mayAllowPermission, requestPermission} from '../snack/browserNotification';
import {useStores} from '../stores';
import * as config from '../config';
import {IApplication} from '../types';
import AccountMenu, {AccountMenuProps} from './AccountMenu';

export const navigationWidth = 256;

interface NavItem {
    id?: string;
    label: string;
    to: string;
    exact?: boolean;
    adminOnly?: boolean;
}

const mainItems: NavItem[] = [
    {label: 'Home', to: '/', exact: true},
    {id: 'navigate-messages', label: 'Messages', to: '/messages'},
    {label: 'Automation', to: '/automation', adminOnly: true},
    {label: 'Connections', to: '/connections'},
];

const manageItems: NavItem[] = [
    {id: 'navigate-apps', label: 'Channels', to: '/channels', exact: true},
    {id: 'navigate-users', label: 'People', to: '/users', adminOnly: true},
    {label: 'Groups', to: '/groups', adminOnly: true},
    {label: 'Integrations', to: '/integrations', adminOnly: true},
    {id: 'navigate-clients', label: 'Signed-in apps', to: '/clients'},
    {id: 'navigate-plugins', label: 'Plugins', to: '/plugins'},
    {label: 'Security and backups', to: '/system', adminOnly: true},
    {label: 'Audit log', to: '/audit', adminOnly: true},
    {label: 'Settings', to: '/settings'},
];

const usesDefaultImage = (image: string) => !image || image.endsWith('defaultapp.png');

export const ChannelIcon = ({app, size = 22}: {app: IApplication; size?: number}) => {
    if (!usesDefaultImage(app.image)) {
        return (
            <Avatar
                src={config.get('url') + app.image}
                variant="rounded"
                alt=""
                sx={{width: size, height: size, borderRadius: size / 24}}
            />
        );
    }
    const Icon = isChatChannel(app)
        ? ChatBubbleOutline
        : app.autoAssign
          ? CampaignOutlined
          : NotificationsNone;
    return <Icon sx={{fontSize: size, color: 'primary.main'}} />;
};

interface IProps extends AccountMenuProps {
    desktop: boolean;
    navOpen: boolean;
    setNavOpen: (open: boolean) => void;
}

const Navigation = observer(({desktop, navOpen, setNavOpen, ...account}: IProps) => {
    const location = useLocation();
    const {appStore, currentUser, messagesStore} = useStores();
    const [askNotifications, setAskNotifications] = React.useState(mayAllowPermission);
    const active = (item: NavItem) =>
        item.exact ? location.pathname === item.to : location.pathname.startsWith(item.to);
    const allowed = (item: NavItem) => !item.adminOnly || currentUser.user.admin;
    const managing = manageItems.some(active);
    const [manageOpen, setManageOpen] = React.useState(managing);
    React.useEffect(() => {
        if (managing) setManageOpen(true);
    }, [managing]);
    const unread = new Map<number, number>();
    messagesStore.get(-1).forEach((message) => {
        if (!message.collaboration?.read && message.senderUserId !== currentUser.user.id) {
            unread.set(message.appid, (unread.get(message.appid) || 0) + 1);
        }
    });

    const channelGroups = [
        {label: 'Alerts', apps: appStore.getItems().filter((app) => !isChatChannel(app))},
        {label: 'Chats', apps: appStore.getItems().filter(isChatChannel)},
    ].filter((group) => group.apps.length > 0);

    const link = (item: NavItem, dense = false) => (
        <ListItemButton
            key={item.to}
            id={item.id}
            className={item.to === '/messages' ? 'all' : undefined}
            component={Link}
            to={item.to}
            selected={active(item)}
            aria-current={active(item) ? 'page' : undefined}
            onClick={() => setNavOpen(false)}
            sx={{minHeight: dense ? 40 : 44, py: 0}}>
            <ListItemText
                primary={item.label}
                slotProps={{primary: {sx: {fontWeight: active(item) ? 700 : dense ? 500 : 600}}}}
            />
        </ListItemButton>
    );

    const content = (
        <Box
            component="nav"
            aria-label="Main"
            sx={{
                minHeight: '100%',
                display: 'flex',
                flexDirection: 'column',
                px: 1.25,
                py: 2.5,
                bgcolor: (theme) => theme.monita.nav,
            }}>
            <Box
                component={Link}
                to="/"
                aria-label="Monita home"
                onClick={() => setNavOpen(false)}
                sx={{alignSelf: 'center', mb: 2.5}}>
                <Logo />
            </Box>
            <List disablePadding>{mainItems.filter(allowed).map((item) => link(item))}</List>

            <Stack direction="row" sx={{alignItems: 'center', mt: 2, pl: 2}}>
                <Typography
                    component="h2"
                    color="textSecondary"
                    sx={{flex: 1, fontSize: '0.875rem', fontWeight: 600}}>
                    Your channels
                </Typography>
                <Tooltip title="Manage channels">
                    <IconButton
                        component={Link}
                        to="/channels"
                        aria-label="Manage channels"
                        color="primary"
                        onClick={() => setNavOpen(false)}>
                        <Add />
                    </IconButton>
                </Tooltip>
            </Stack>
            {appStore.getItems().length === 0 && (
                <Typography variant="body2" color="textSecondary" sx={{px: 2, py: 1}}>
                    No channels yet
                </Typography>
            )}
            {channelGroups.map((group) => (
                <List
                    key={group.label}
                    disablePadding
                    sx={{mb: 1}}
                    subheader={
                        <Typography
                            component="li"
                            variant="body2"
                            color="textSecondary"
                            sx={{display: 'flex', justifyContent: 'space-between', px: 2, py: 0.5}}>
                            <span>{group.label}</span>
                            <span>{group.apps.length}</span>
                        </Typography>
                    }>
                    {group.apps.map((app) => {
                        const to = `/channels/${app.id}`;
                        const count = unread.get(app.id) || 0;
                        return (
                            <ListItemButton
                                key={app.id}
                                className="item channel-shortcut"
                                component={Link}
                                to={to}
                                selected={location.pathname === to}
                                onClick={() => setNavOpen(false)}
                                sx={{minHeight: 42, py: 0, gap: 1.25}}>
                                <ChannelIcon app={app} />
                                <ListItemText
                                    primary={app.name}
                                    slotProps={{
                                        primary: {
                                            noWrap: true,
                                            sx: {fontWeight: count ? 700 : 500},
                                        },
                                    }}
                                />
                                {app.autoAssign && (
                                    <Public
                                        titleAccess="Everyone gets this channel"
                                        sx={{fontSize: 17, color: 'text.secondary'}}
                                    />
                                )}
                                {app.receiveNotifications === false && (
                                    <NotificationsOff
                                        titleAccess="Muted"
                                        sx={{fontSize: 17, color: 'text.secondary'}}
                                    />
                                )}
                                {count > 0 && (
                                    <Typography
                                        component="span"
                                        aria-label={`${count} unread`}
                                        color="primary"
                                        sx={{fontSize: '0.875rem', fontWeight: 700}}>
                                        {count}
                                    </Typography>
                                )}
                            </ListItemButton>
                        );
                    })}
                </List>
            ))}

            <Box sx={{mt: 'auto', pt: 3}}>
                {askNotifications && (
                    <Button
                        fullWidth
                        variant="outlined"
                        sx={{mb: 1.5}}
                        onClick={() => {
                            requestPermission();
                            setAskNotifications(false);
                        }}>
                        Turn on notifications
                    </Button>
                )}
                <ListItemButton
                    id="navigate-manage"
                    aria-expanded={manageOpen}
                    onClick={() => setManageOpen((open) => !open)}
                    sx={{minHeight: 44, py: 0}}>
                    <ListItemText
                        primary="People and server"
                        slotProps={{primary: {sx: {fontWeight: managing ? 700 : 600}}}}
                    />
                    {manageOpen ? <ExpandLess /> : <ExpandMore />}
                </ListItemButton>
                <Collapse in={manageOpen}>
                    <List disablePadding sx={{pl: 1}}>
                        {manageItems.filter(allowed).map((item) => link(item, true))}
                    </List>
                </Collapse>
                {desktop && <AccountMenu {...account} />}
            </Box>
        </Box>
    );

    if (!desktop) {
        return (
            <Drawer
                open={navOpen}
                onClose={() => setNavOpen(false)}
                sx={{'& .MuiDrawer-paper': {width: navigationWidth + 24}}}>
                {content}
            </Drawer>
        );
    }
    return (
        <Box
            id="message-navigation"
            sx={{
                width: navigationWidth,
                flexShrink: 0,
                position: 'sticky',
                top: 0,
                height: '100vh',
                overflowY: 'auto',
            }}>
            {content}
        </Box>
    );
});

export default Navigation;
