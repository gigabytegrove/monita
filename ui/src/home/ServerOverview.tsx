import React from 'react';
import {Box, Stack, Typography} from '@mui/material';
import {Link} from 'react-router';
import {observer} from 'mobx-react-lite';
import ChannelIcon from '../application/ChannelIcon';
import {useStores} from '../stores';
import * as config from '../config';

const Fact = ({label, to, children}: {label: string; to?: string; children: React.ReactNode}) => (
    <Stack direction="row" spacing={2} sx={{py: 0.75, justifyContent: 'space-between'}}>
        <Typography component="dt" sx={{fontWeight: 600}}>
            {to ? (
                <Box component={Link} to={to} sx={{color: 'primary.main', textDecoration: 'none'}}>
                    {label}
                </Box>
            ) : (
                label
            )}
        </Typography>
        <Typography component="dd" color="textSecondary" sx={{m: 0, textAlign: 'right'}}>
            {children}
        </Typography>
    </Stack>
);

/** Version, access and totals, with a way into each. */
export const ServerOverview = observer(() => {
    const {appStore, userStore, clientStore, pluginStore, groupStore, currentUser} = useStores();
    const admin = currentUser.user.admin;

    React.useEffect(() => {
        void clientStore.refresh();
        void pluginStore.refresh();
        if (admin) {
            void userStore.refresh();
            void groupStore.refresh();
        }
    }, [admin, clientStore, pluginStore, userStore, groupStore]);

    const apps = appStore.getItems();
    const shared = apps.filter((app) => app.autoAssign).length;
    const muted = apps.filter((app) => app.receiveNotifications === false).length;
    const plugins = pluginStore.getItems();
    const enabled = plugins.filter((plugin) => plugin.enabled).length;
    const signIn = [
        config.get('localAuth') && 'Password',
        config.get('oidc') && 'Single sign-on',
    ].filter(Boolean);

    return (
        <Box component="section" id="server-overview">
            <Typography variant="h6" component="h2" sx={{mb: 0.5}}>
                Your server
            </Typography>
            <Box component="dl" sx={{m: 0}}>
                <Fact label="Status">
                    {currentUser.connectionErrorMessage ? 'Can’t be reached' : 'Connected'}
                </Fact>
                <Fact label="Version">{config.get('version').version}</Fact>
                <Fact label="Signed in as">
                    {currentUser.user.name}, {admin ? 'administrator' : 'member'}
                </Fact>
                {signIn.length > 0 && <Fact label="Sign-in">{signIn.join(', ')}</Fact>}
                <Fact label="Channels" to="/channels">
                    {[
                        apps.length,
                        shared > 0 && `${shared} for everyone`,
                        muted > 0 && `${muted} muted`,
                    ]
                        .filter((part) => part !== false)
                        .join(', ')}
                </Fact>
                {admin && (
                    <>
                        <Fact label="People" to="/users">
                            {userStore.getItems().length}
                        </Fact>
                        <Fact label="Groups" to="/groups">
                            {groupStore.getItems().length}
                        </Fact>
                    </>
                )}
                <Fact label="Signed-in apps" to="/clients">
                    {clientStore.getItems().length}
                </Fact>
                <Fact label="Plugins" to="/plugins">
                    {plugins.length === 0 ? 'None' : `${plugins.length}, ${enabled} on`}
                </Fact>
                {admin && (
                    <Fact label="Audit log" to="/audit">
                        Who changed what
                    </Fact>
                )}
            </Box>
        </Box>
    );
});

/** The channels that were active most recently. */
export const RecentChannels = observer(() => {
    const {appStore} = useStores();
    const used = (value?: string | null) => (value ? Date.parse(value) : 0);
    const apps = [...appStore.getItems()]
        .sort((a, b) => used(b.lastUsed) - used(a.lastUsed))
        .slice(0, 6);
    if (apps.length === 0) return null;
    return (
        <Box component="section" id="recent-channels" sx={{mt: 4}}>
            <Typography variant="h6" component="h2" sx={{mb: 1}}>
                Recent channels
            </Typography>
            <Box
                sx={{
                    display: 'grid',
                    gridTemplateColumns: {xs: 'minmax(0, 1fr)', sm: 'repeat(2, minmax(0, 1fr))'},
                    columnGap: 3,
                }}>
                {apps.map((app) => (
                    <Stack
                        key={app.id}
                        component={Link}
                        to={`/channels/${app.id}`}
                        direction="row"
                        spacing={1.5}
                        sx={{
                            alignItems: 'center',
                            py: 1,
                            color: 'text.primary',
                            textDecoration: 'none',
                            '&:hover strong': {color: 'primary.main'},
                        }}>
                        <ChannelIcon app={app} size={30} />
                        <Box sx={{minWidth: 0}}>
                            <Typography
                                component="strong"
                                noWrap
                                sx={{display: 'block', fontWeight: 650}}>
                                {app.name}
                            </Typography>
                            <Typography variant="body2" color="textSecondary" noWrap>
                                {[
                                    app.description,
                                    app.autoAssign && 'For everyone',
                                    app.receiveNotifications === false && 'Muted',
                                ]
                                    .filter(Boolean)
                                    .join(' · ') || 'No description'}
                            </Typography>
                        </Box>
                    </Stack>
                ))}
            </Box>
        </Box>
    );
});
