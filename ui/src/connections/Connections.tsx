import React from 'react';
import {
    Box,
    Button,
    Stack,
    Table,
    TableBody,
    TableCell,
    TableContainer,
    TableHead,
    TableRow,
    Typography,
} from '@mui/material';
import CalendarMonth from '@mui/icons-material/CalendarMonth';
import Code from '@mui/icons-material/Code';
import Computer from '@mui/icons-material/Computer';
import ExtensionOutlined from '@mui/icons-material/ExtensionOutlined';
import HomeOutlined from '@mui/icons-material/HomeOutlined';
import MailOutline from '@mui/icons-material/EmailOutlined';
import PhoneAndroid from '@mui/icons-material/PhoneAndroid';
import RssFeed from '@mui/icons-material/RssFeed';
import Sensors from '@mui/icons-material/Sensors';
import Subject from '@mui/icons-material/Subject';
import Webhook from '@mui/icons-material/Webhook';
import {Link, useSearchParams} from 'react-router';
import {observer} from 'mobx-react-lite';
import TimeAgo from 'react-timeago';
import Bubble from '../common/Bubble';
import ConfirmDialog from '../common/ConfirmDialog';
import DefaultPage from '../common/DefaultPage';
import {TimeAgoFormatter} from '../common/TimeAgoFormatter';
import {useStores} from '../stores';
import {IClient} from '../types';
import ConnectDialog, {ConnectTarget} from './ConnectDialog';
import {ApiApp, loadApiApps, Source, SourceKind, useSources} from './useConnections';

const sourceIcons: Record<SourceKind, React.ElementType> = {
    'home-assistant': HomeOutlined,
    webhook: Webhook,
    mqtt: Sensors,
    syslog: Subject,
    calendar: CalendarMonth,
    rss: RssFeed,
    email: MailOutline,
    plugin: ExtensionOutlined,
};

const clientApps = {
    android: 'Monita for Android',
    chrome: 'Monita for Chrome',
    'home-assistant': 'Monita for Home Assistant',
    web: 'Monita on the web',
    other: 'Another app',
};

/** Older sessions didn't say which app they are, so fall back to the name. */
export const clientKind = (client: IClient): keyof typeof clientApps => {
    if (client.kind && client.kind !== 'other') return client.kind;
    if (/android|pixel|galaxy|samsung/i.test(client.name)) return 'android';
    if (/monita for chrome/i.test(client.name)) return 'chrome';
    if (/home.?assistant/i.test(client.name)) return 'home-assistant';
    if (/^(chrome|firefox|safari|edge|opera|ios|crios)\b/i.test(client.name)) return 'web';
    return 'other';
};

const NameCell = ({icon: Icon, name}: {icon: React.ElementType; name: string}) => (
    <TableCell component="th" scope="row">
        <Stack direction="row" spacing={1.5} sx={{alignItems: 'center'}}>
            <Icon color="primary" sx={{fontSize: 22}} />
            <Typography sx={{fontWeight: 650}}>{name}</Typography>
        </Stack>
    </TableCell>
);

const When = ({date}: {date?: string | null}) =>
    date ? <TimeAgo date={date} formatter={TimeAgoFormatter.long} /> : <span>Not yet</span>;

const Section = ({
    title,
    description,
    columns,
    children,
    empty,
}: {
    title: string;
    description: string;
    columns: string[];
    children: React.ReactNode[];
    empty: string;
}) => (
    <Box component="section">
        <Typography variant="h6" component="h2">
            {title}
        </Typography>
        <Typography color="textSecondary">{description}</Typography>
        {children.length === 0 ? (
            <Typography sx={{mt: 1.5}}>{empty}</Typography>
        ) : (
            <TableContainer>
                <Table sx={{minWidth: 620, tableLayout: 'fixed', '& td, & th': {px: 0, pr: 1}}}>
                    <TableHead>
                        <TableRow>
                            {columns.map((column, index) => (
                                <TableCell
                                    key={column || index}
                                    sx={{width: ['32%', '26%', '20%', '22%'][index]}}>
                                    {column}
                                </TableCell>
                            ))}
                        </TableRow>
                    </TableHead>
                    <TableBody sx={{'& tr:last-of-type > *': {border: 0}}}>{children}</TableBody>
                </Table>
            </TableContainer>
        )}
    </Box>
);

const SourceRow = ({source}: {source: Source}) => (
    <TableRow>
        <NameCell icon={sourceIcons[source.kind]} name={source.name} />
        <TableCell>{source.channel}</TableCell>
        <TableCell
            sx={{
                fontWeight: 600,
                color:
                    source.state === 'ok'
                        ? 'success.main'
                        : source.state === 'problem'
                          ? 'error.main'
                          : 'text.secondary',
            }}>
            {source.status}
        </TableCell>
        <TableCell>{source.lastHeard ? <When date={source.lastHeard} /> : '—'}</TableCell>
    </TableRow>
);

const Connections = observer(() => {
    const {appStore, clientStore, currentUser} = useStores();
    const admin = currentUser.user.admin;
    const apps = appStore.getItems();
    const clients = clientStore.getItems();
    const {sources, failed} = useSources(admin, apps);
    const [apiApps, setApiApps] = React.useState<ApiApp[]>([]);
    const [params, setParams] = useSearchParams();
    const requested = params.get('add') as ConnectTarget | null;
    const [adding, setAdding] = React.useState<ConnectTarget | undefined>(requested ?? undefined);
    const [removing, setRemoving] = React.useState<IClient>();

    React.useEffect(() => {
        void clientStore.refresh();
        if (admin)
            loadApiApps()
                .then(setApiApps)
                .catch(() => undefined);
    }, [admin, adding]);

    const problems = (sources || []).filter((source) => source.state === 'problem');
    const total = (sources?.length || 0) + clients.length + apiApps.length;
    const summary =
        `${total} ${total === 1 ? 'thing' : 'things'} connected.` +
        (problems.length === 1
            ? ' One needs a look.'
            : problems.length > 1
              ? ` ${problems.length} need a look.`
              : '');
    const canSend = (app: ApiApp) => {
        const ids = (app.allowedApplicationIds || '').match(/\d+/g)?.map(Number) || [];
        if (ids.length === 0) return 'Every channel';
        return ids.map((id) => apps.find((item) => item.id === id)?.name || `#${id}`).join(', ');
    };

    return (
        <DefaultPage
            title="Connections"
            description={summary}
            maxWidth={1080}
            rightControl={
                <Stack direction="row" spacing={1}>
                    <Button id="add-phone" variant="outlined" onClick={() => setAdding('phone')}>
                        Add a phone
                    </Button>
                    <Button
                        id="add-connection"
                        variant="contained"
                        onClick={() => setAdding(admin ? 'other' : 'chrome')}>
                        Connect something
                    </Button>
                </Stack>
            }>
            {failed && (
                <Bubble tone="warning">
                    Monita couldn’t load your services. It will keep trying.
                </Bubble>
            )}
            {problems.map((source) => (
                <Bubble key={source.key} tone="warning">
                    <Stack
                        direction={{xs: 'column', sm: 'row'}}
                        spacing={1.5}
                        sx={{alignItems: {sm: 'center'}}}>
                        <Box sx={{flex: 1, minWidth: 0}}>
                            <Typography variant="h6" component="h2">
                                {source.name}: {source.status.toLowerCase()}
                            </Typography>
                            <Typography sx={{overflowWrap: 'anywhere'}}>
                                {source.problem ||
                                    `${source.channel} won’t hear from it until this is fixed.`}
                            </Typography>
                        </Box>
                        <Button component={Link} to={source.page} variant="contained">
                            Fix it
                        </Button>
                    </Stack>
                </Bubble>
            ))}
            {admin && sources && (
                <Section
                    title="Sends to Monita"
                    description="Services that feed your channels"
                    columns={['Source', 'Channel', 'Status', 'Last heard']}
                    empty="Nothing yet. Connect Home Assistant, a webhook or a feed to get started.">
                    {sources.map((source) => (
                        <SourceRow key={source.key} source={source} />
                    ))}
                </Section>
            )}
            <Section
                title="Your apps"
                description="Where you read and answer"
                columns={['Name', 'App', 'Last used', '']}
                empty="No signed-in apps.">
                {clients.map((client) => {
                    const kind = clientKind(client);
                    const current = client.id === currentUser.user.clientId;
                    return (
                        <TableRow key={client.id}>
                            <NameCell
                                icon={
                                    kind === 'android'
                                        ? PhoneAndroid
                                        : kind === 'home-assistant'
                                          ? HomeOutlined
                                          : Computer
                                }
                                name={client.name}
                            />
                            <TableCell>
                                {clientApps[kind]} {client.appVersion}
                            </TableCell>
                            <TableCell>
                                {current ? 'This browser' : <When date={client.lastUsed} />}
                            </TableCell>
                            <TableCell>
                                {!current && (
                                    <Button
                                        aria-label={`Disconnect ${client.name}`}
                                        onClick={() => setRemoving(client)}>
                                        Disconnect
                                    </Button>
                                )}
                            </TableCell>
                        </TableRow>
                    );
                })}
            </Section>
            {admin && (
                <Section
                    title="Apps using the API"
                    description="Your own software, each with its own key"
                    columns={['App', 'Channels', 'Status', '']}
                    empty="None yet. Anything that can make a web request can send to Monita.">
                    {apiApps.map((app) => (
                        <TableRow key={app.id}>
                            <NameCell icon={Code} name={app.name} />
                            <TableCell>{canSend(app)}</TableCell>
                            <TableCell>{app.enabled ? 'On' : 'Turned off'}</TableCell>
                            <TableCell>
                                <Button component={Link} to="/system">
                                    Manage
                                </Button>
                            </TableCell>
                        </TableRow>
                    ))}
                </Section>
            )}
            {adding && (
                <ConnectDialog
                    admin={admin}
                    initial={adding}
                    onClose={() => {
                        setAdding(undefined);
                        if (requested) setParams({}, {replace: true});
                    }}
                />
            )}
            {removing && (
                <ConfirmDialog
                    title={`Disconnect ${removing.name}?`}
                    text="It is signed out right away and has to be connected again to get messages."
                    fClose={() => setRemoving(undefined)}
                    fOnSubmit={() => clientStore.remove(removing.id)}
                    requireElevated
                />
            )}
        </DefaultPage>
    );
});

export default Connections;
