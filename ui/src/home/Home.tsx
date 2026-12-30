import React from 'react';
import axios from 'axios';
import {Box, Button, Stack, TextField, Typography} from '@mui/material';
import {Link} from 'react-router';
import {observer} from 'mobx-react-lite';
import TimeAgo from 'react-timeago';
import AcknowledgeActions from '../message/AcknowledgeActions';
import MessageImages from '../message/MessageImages';
import Bubble from '../common/Bubble';
import LoadingSpinner from '../common/LoadingSpinner';
import {TimeAgoFormatter} from '../common/TimeAgoFormatter';
import {useSources} from '../connections/useConnections';
import {useStores} from '../stores';
import * as config from '../config';
import {UpdateAvailableBanner} from '../update/UpdateStatus';
import {RecentChannels, ServerOverview} from './ServerOverview';
import {IMessage, IQuietHoursPolicy, IUpcomingItem} from '../types';

const AllMessages = -1;
const HighPriority = 8;

const api = (path: string) => config.get('url') + path;

const clock = (date: Date) =>
    date.toLocaleTimeString(undefined, {hour: 'numeric', minute: '2-digit'});

/** "4:48 PM" today, "Fri 8:00 AM" on another day. */
const when = (value: string | Date) => {
    const date = new Date(value);
    const today = date.toDateString() === new Date().toDateString();
    return today
        ? clock(date)
        : `${date.toLocaleDateString(undefined, {weekday: 'short'})} ${clock(date)}`;
};

type Reason = 'alert' | 'mention' | 'assigned';

const reasonFor = (message: IMessage, userId: number): Reason | undefined => {
    const work = message.collaboration;
    if (work?.assignedUserId === userId && work.status !== 'resolved') return 'assigned';
    if (work?.mentioned && !work.read) return 'mention';
    if (
        message.priority >= HighPriority &&
        !message.acknowledged &&
        !message.acknowledgedByAnyone &&
        work?.status !== 'resolved' &&
        message.senderUserId !== userId
    ) {
        return 'alert';
    }
    return undefined;
};

const useUpcoming = (signal: string) => {
    const [items, setItems] = React.useState<IUpcomingItem[]>([]);
    const [quiet, setQuiet] = React.useState<IQuietHoursPolicy>();
    React.useEffect(() => {
        let current = true;
        const load = () =>
            axios
                .get<IUpcomingItem[]>(api('automation/upcoming'))
                .then(({data}) => current && setItems(data || []))
                .catch(() => undefined);
        void load();
        const timer = window.setInterval(() => void load(), 30000);
        return () => {
            current = false;
            window.clearInterval(timer);
        };
    }, [signal]);
    React.useEffect(() => {
        axios
            .get<IQuietHoursPolicy>(api('automation/quiet-hours'))
            .then(({data}) => setQuiet(data))
            .catch(() => undefined);
    }, []);
    return {items, quiet};
};

const describe = (item: IUpcomingItem) => {
    if (item.type === 'escalation') {
        return `${item.title} goes to ${item.target || 'the next person'} unless someone acknowledges it`;
    }
    if (item.type === 'digest') {
        return item.count
            ? `Your digest, ${item.count} ${item.count === 1 ? 'message' : 'messages'} so far`
            : 'Your digest';
    }
    return `${item.title} to ${item.channelName}`;
};

interface NeedProps {
    message: IMessage;
    reason: Reason;
    lead: boolean;
    escalation?: IUpcomingItem;
}

const NeedCard = observer(({message, reason, lead, escalation}: NeedProps) => {
    const {appStore, messagesStore, snackManager} = useStores();
    const [reply, setReply] = React.useState('');
    const [replying, setReplying] = React.useState(reason === 'mention');
    const [busy, setBusy] = React.useState(false);
    const channel = appStore.getName(message.appid);
    const acknowledged = Boolean(message.acknowledged);

    const run = async (action: () => Promise<unknown>) => {
        if (busy) return;
        setBusy(true);
        try {
            await action();
        } finally {
            setBusy(false);
        }
    };
    const markRead = () => axios.post(api(`message/${message.id}/read`));
    const sendReply = () =>
        run(async () => {
            await axios.post(api(`message/${message.id}/reply`), {message: reply.trim()});
            await markRead();
            snackManager.snack('Reply sent');
            setReply('');
            await messagesStore.refreshByApp(AllMessages);
        });
    const setStatus = (status: 'open' | 'resolved') =>
        run(async () => {
            await axios.put(api(`message/${message.id}/status`), {status});
            messagesStore.setStatus(message, status);
        });
    const resolved = message.collaboration?.status === 'resolved';
    const archive = () => void run(() => messagesStore.archiveSingle(message));

    const lines = {
        alert: acknowledged
            ? 'You acknowledged this. Everyone in the channel can see that.'
            : escalation
              ? `Nobody has acknowledged it, so it goes to ${escalation.target || 'the next person'} at ${when(escalation.at)}.`
              : 'Nobody has acknowledged it yet.',
        mention: '',
        assigned: resolved ? 'You resolved this.' : '',
    };

    return (
        <Bubble
            component="article"
            className="needs-you"
            tone={lead || reason === 'alert' ? 'attention' : 'plain'}
            sx={{gridColumn: lead ? '1 / -1' : undefined}}>
            <Typography color="textSecondary">
                <Box component="strong" sx={{color: 'primary.main'}}>
                    {reason === 'mention' ? message.senderName || channel : channel}
                </Box>
                {reason === 'mention'
                    ? ` mentioned you in ${channel}, `
                    : reason === 'assigned'
                      ? ' assigned to you, '
                      : ', '}
                {when(message.date)}
            </Typography>
            <Typography
                component="h2"
                sx={{
                    fontSize: lead ? '1.55rem' : '1.15rem',
                    lineHeight: 1.25,
                    fontWeight: reason === 'mention' ? 500 : 700,
                    letterSpacing: lead ? '-0.015em' : undefined,
                    mt: 0.5,
                    overflowWrap: 'anywhere',
                }}>
                {reason === 'mention' ? message.message : message.title || message.message}
            </Typography>
            {reason !== 'mention' && message.title && message.message && (
                <Typography sx={{mt: 0.5, overflowWrap: 'anywhere'}}>
                    {message.message.length > 220
                        ? message.message.slice(0, 220) + '…'
                        : message.message}
                </Typography>
            )}
            <MessageImages attachments={message.collaboration?.attachments} />
            {lines[reason] && (
                <Typography color="textSecondary" sx={{mt: 0.75}} role="status">
                    {lines[reason]}
                </Typography>
            )}
            <Box sx={{mt: 2}}>
                {reason === 'alert' ? (
                    <AcknowledgeActions
                        acknowledged={acknowledged}
                        onAcknowledge={() =>
                            void run(() => messagesStore.setAcknowledged(message, !acknowledged))
                        }
                        onArchive={archive}>
                        {!acknowledged && !replying && (
                            <Button variant="outlined" onClick={() => setReplying(true)}>
                                Reply
                            </Button>
                        )}
                        <Button component={Link} to={`/channels/${message.appid}`}>
                            Open {channel}
                        </Button>
                    </AcknowledgeActions>
                ) : reason === 'assigned' ? (
                    <Stack direction="row" spacing={1} useFlexGap sx={{flexWrap: 'wrap'}}>
                        {resolved ? (
                            <>
                                <Button variant="contained" onClick={archive}>
                                    Archive
                                </Button>
                                <Button onClick={() => void setStatus('open')}>Reopen</Button>
                            </>
                        ) : (
                            <Button variant="contained" onClick={() => void setStatus('resolved')}>
                                Resolve
                            </Button>
                        )}
                        <Button component={Link} to={`/channels/${message.appid}`}>
                            Open {channel}
                        </Button>
                    </Stack>
                ) : null}
                {replying && (
                    <Stack
                        component="form"
                        direction="row"
                        spacing={1}
                        sx={{mt: reason === 'mention' ? 0 : 1.5, alignItems: 'center'}}
                        onSubmit={(event) => {
                            event.preventDefault();
                            if (reply.trim()) void sendReply();
                        }}>
                        <TextField
                            size="small"
                            fullWidth
                            value={reply}
                            onChange={(event) => setReply(event.target.value)}
                            placeholder={
                                reason === 'mention'
                                    ? `Reply to ${message.senderName || channel}`
                                    : 'Reply to everyone on this alert'
                            }
                            slotProps={{htmlInput: {'aria-label': 'Reply'}}}
                        />
                        <Button type="submit" variant="contained" disabled={busy || !reply.trim()}>
                            Send
                        </Button>
                        {reason === 'mention' && !reply && (
                            <Button
                                onClick={() =>
                                    void run(async () => {
                                        await markRead();
                                        await messagesStore.refreshByApp(AllMessages);
                                    })
                                }>
                                Done
                            </Button>
                        )}
                    </Stack>
                )}
            </Box>
        </Bubble>
    );
});

const Home = observer(() => {
    const {appStore, currentUser, messagesStore} = useStores();
    const userId = currentUser.user.id;
    const admin = currentUser.user.admin;
    // Something you just dealt with stays put, so you can archive or undo it.
    const [handled] = React.useState(() => new Map<number, Reason>());

    React.useEffect(() => {
        if (!messagesStore.loaded(AllMessages)) void messagesStore.loadMore(AllMessages);
    }, [messagesStore, messagesStore.loaded(AllMessages)]);

    const messages = messagesStore.get(AllMessages);
    const loaded = messagesStore.loaded(AllMessages);
    const needs: {message: IMessage; reason: Reason}[] = [];
    const rest: IMessage[] = [];
    let open = 0;
    messages.forEach((message) => {
        const now = reasonFor(message, userId);
        if (now) {
            open += 1;
            handled.set(message.id, now);
        }
        const finishedHere =
            handled.has(message.id) &&
            ((handled.get(message.id) === 'alert' && message.acknowledged) ||
                (handled.get(message.id) === 'assigned' &&
                    message.collaboration?.status === 'resolved'));
        const reason = now || (finishedHere ? handled.get(message.id) : undefined);
        if (reason) needs.push({message, reason});
        else rest.push(message);
    });
    const rank = {alert: 0, assigned: 1, mention: 2};
    needs.sort((a, b) => rank[a.reason] - rank[b.reason] || b.message.id - a.message.id);

    const {items: upcoming, quiet} = useUpcoming(
        messages
            .slice(0, 50)
            .map((message) => `${message.id}${message.acknowledged ? 'a' : ''}`)
            .join()
    );
    const {sources} = useSources(admin, appStore.getItems());

    const quietStart = React.useMemo(() => {
        if (!quiet?.enabled) return undefined;
        const date = new Date();
        date.setHours(Math.floor(quiet.startMinute / 60), quiet.startMinute % 60, 0, 0);
        return date > new Date() ? date : undefined;
    }, [quiet]);

    if (!loaded) return <LoadingSpinner />;

    return (
        <Box
            sx={{
                display: 'grid',
                gridTemplateColumns: {xs: 'minmax(0, 1fr)', lg: 'minmax(0, 1fr) 300px'},
                gap: {xs: 4, lg: 5},
                maxWidth: 1240,
                mx: 'auto',
                pb: 4,
            }}>
            <Box component="main" sx={{minWidth: 0}}>
                {admin && (
                    <Box sx={{mb: 2, '&:empty': {display: 'none'}}}>
                        <UpdateAvailableBanner />
                    </Box>
                )}
                <Typography variant="h4" component="h1" sx={{mb: 2.5}}>
                    {open === 0
                        ? 'Nothing needs you'
                        : open === 1
                          ? '1 thing needs you'
                          : `${open} things need you`}
                </Typography>
                <Box
                    sx={{
                        display: 'grid',
                        gridTemplateColumns: {
                            xs: 'minmax(0, 1fr)',
                            md: 'repeat(2, minmax(0, 1fr))',
                        },
                        gap: 1.75,
                    }}>
                    {needs.map(({message, reason}, index) => (
                        <NeedCard
                            key={message.id}
                            message={message}
                            reason={reason}
                            lead={index === 0}
                            escalation={upcoming.find(
                                (item) =>
                                    item.type === 'escalation' && item.messageId === message.id
                            )}
                        />
                    ))}
                </Box>

                <Typography variant="h6" component="h2" sx={{mt: needs.length ? 4 : 0, mb: 0.5}}>
                    {needs.length ? 'Everything else' : 'Recent messages'}
                </Typography>
                {rest.length === 0 && (
                    <Typography color="textSecondary">
                        {messages.length === 0
                            ? 'No messages yet. They show up here as soon as something sends one.'
                            : 'That’s all of it.'}
                    </Typography>
                )}
                {rest.slice(0, 12).map((message) => (
                    <Box
                        key={message.id}
                        component={Link}
                        to={`/channels/${message.appid}`}
                        sx={{
                            display: 'grid',
                            gridTemplateColumns: {
                                xs: 'minmax(0, 1fr) auto',
                                sm: '140px minmax(0, 1fr) auto',
                            },
                            columnGap: 2,
                            py: 1.4,
                            borderBottom: 1,
                            borderColor: 'divider',
                            color: 'text.primary',
                            textDecoration: 'none',
                            '&:hover strong': {color: 'primary.main'},
                        }}>
                        <Typography component="strong" noWrap sx={{fontWeight: 700}}>
                            {appStore.getName(message.appid)}
                        </Typography>
                        <Typography
                            noWrap
                            sx={{
                                gridColumn: {xs: '1 / -1', sm: 'auto'},
                                gridRow: {xs: 2, sm: 'auto'},
                            }}>
                            {message.senderName ? `${message.senderName}: ` : ''}
                            {message.senderName
                                ? message.message
                                : message.title || message.message}
                        </Typography>
                        <Typography color="textSecondary">
                            <TimeAgo date={message.date} formatter={TimeAgoFormatter.narrow} />
                        </Typography>
                    </Box>
                ))}
                {rest.length > 12 && (
                    <Button component={Link} to="/messages" sx={{mt: 1}}>
                        See all messages
                    </Button>
                )}
                <RecentChannels />
            </Box>

            <Stack component="aside" spacing={4} sx={{minWidth: 0}}>
                <Box component="section">
                    <Typography variant="h6" component="h2" sx={{mb: 1}}>
                        Coming up
                    </Typography>
                    {upcoming.length === 0 && !quietStart ? (
                        <Typography color="textSecondary">Nothing scheduled this week.</Typography>
                    ) : (
                        <Stack component="ol" spacing={1.5} sx={{listStyle: 'none', m: 0, p: 0}}>
                            {upcoming.slice(0, 6).map((item) => (
                                <Box
                                    component="li"
                                    key={`${item.type}-${item.messageId || item.title}-${item.at}`}>
                                    <Typography
                                        component="strong"
                                        sx={{
                                            display: 'block',
                                            fontWeight: 700,
                                            color:
                                                item.type === 'escalation'
                                                    ? 'warning.main'
                                                    : undefined,
                                        }}>
                                        {when(item.at)}
                                    </Typography>
                                    <Typography sx={{overflowWrap: 'anywhere'}}>
                                        {describe(item)}
                                    </Typography>
                                </Box>
                            ))}
                            {quietStart && (
                                <Box component="li">
                                    <Typography component="strong" sx={{fontWeight: 700}}>
                                        {clock(quietStart)}
                                    </Typography>
                                    <Typography>Your quiet hours start</Typography>
                                </Box>
                            )}
                        </Stack>
                    )}
                    {admin && (
                        <Button component={Link} to="/automation" sx={{mt: 1, ml: -1.25}}>
                            See all automation
                        </Button>
                    )}
                </Box>
                {admin && sources && (
                    <Box component="section">
                        <Typography variant="h6" component="h2" sx={{mb: 0.5}}>
                            Coming in
                        </Typography>
                        {sources.length === 0 && (
                            <Typography color="textSecondary">
                                No services send to Monita yet.
                            </Typography>
                        )}
                        {sources.slice(0, 6).map((source) => (
                            <Stack key={source.key} direction="row" spacing={1.5} sx={{py: 0.9}}>
                                <Typography noWrap sx={{flex: 1, fontWeight: 600}}>
                                    {source.name}
                                </Typography>
                                <Typography
                                    sx={{
                                        color:
                                            source.state === 'ok'
                                                ? 'success.main'
                                                : source.state === 'problem'
                                                  ? 'error.main'
                                                  : 'text.secondary',
                                        fontWeight: source.state === 'problem' ? 600 : 400,
                                    }}>
                                    {source.status}
                                </Typography>
                            </Stack>
                        ))}
                        <Button component={Link} to="/connections" sx={{ml: -1.25}}>
                            See everything connected
                        </Button>
                    </Box>
                )}
                <ServerOverview />
            </Stack>
        </Box>
    );
});

export default Home;
