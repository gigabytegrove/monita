import React from 'react';
import axios, {AxiosError} from 'axios';
import {
    Alert,
    Box,
    Button,
    Checkbox,
    LinearProgress,
    Radio,
    Stack,
    TextField,
    Typography,
} from '@mui/material';
import CheckCircle from '@mui/icons-material/CheckCircle';
import {observer} from 'mobx-react-lite';
import Bubble from '../common/Bubble';
import Logo from '../common/Logo';
import PairingPanel, {usePairing} from '../connections/PairingPanel';
import AppearancePicker, {AppearanceProps} from '../layout/AppearancePicker';
import {useStores} from '../stores';
import * as config from '../config';

const progressKey = 'monita-setup-step';
const channelsKey = 'monita-setup-channels';
const api = (path: string) => config.get('url') + path;

const clearProgress = () => {
    window.sessionStorage.removeItem(progressKey);
    window.sessionStorage.removeItem(channelsKey);
};

/** Decides whether a new server still needs its owner. */
export const useFirstRunSetup = (authenticating: boolean, loggedIn: boolean) => {
    const [active, setActive] = React.useState(
        () => window.sessionStorage.getItem(progressKey) !== null
    );
    React.useEffect(() => {
        if (authenticating || loggedIn) return;
        axios
            .create()
            .get<{required: boolean}>(api('setup'))
            .then(({data}) => {
                setActive(data.required);
                if (!data.required) clearProgress();
            })
            .catch(() => undefined);
    }, [authenticating, loggedIn]);
    // Wait for the first sign-in check, so a reload continues at the right step.
    const [ready, setReady] = React.useState(!authenticating);
    React.useEffect(() => {
        if (!authenticating) setReady(true);
    }, [authenticating]);
    return {
        active: active && ready,
        finish: () => {
            clearProgress();
            setActive(false);
        },
    };
};

const starters = [
    {
        key: 'servers',
        name: 'Servers',
        about: 'Alerts from machines and services',
        params: {channelType: 'notification', defaultPriority: 5},
        on: true,
    },
    {
        key: 'house',
        name: 'House',
        about: 'Doors, cameras and Home Assistant',
        params: {channelType: 'notification', defaultPriority: 5},
        on: true,
    },
    {
        key: 'chat',
        name: 'Team chat',
        about: 'People talking to each other',
        params: {channelType: 'chat', allowMemberPost: true, autoAssign: true},
        on: true,
    },
    {
        key: 'announcements',
        name: 'Announcements',
        about: 'One-way messages to everyone',
        params: {channelType: 'notification', autoAssign: true},
        on: false,
    },
];

interface ChannelChoice {
    on: boolean;
    name: string;
    /** Set once created, so going back renames the channel instead of adding another. */
    id?: number;
}

type ChannelChoices = Record<string, ChannelChoice>;

const loadChannels = (): ChannelChoices => {
    const defaults = Object.fromEntries(
        starters.map(({key, name, on}) => [key, {name, on} as ChannelChoice])
    );
    try {
        const saved = window.sessionStorage.getItem(channelsKey);
        return saved ? {...defaults, ...(JSON.parse(saved) as ChannelChoices)} : defaults;
    } catch {
        return defaults;
    }
};

/** Explains what is wrong with a channel name, if anything. */
const nameProblem = (channels: ChannelChoices, key: string) => {
    const {on, name} = channels[key];
    if (!on) return '';
    const clean = name.trim().toLowerCase();
    if (!clean) return 'Give this channel a name.';
    const taken = Object.entries(channels).some(
        ([other, item]) => other !== key && item.on && item.name.trim().toLowerCase() === clean
    );
    return taken ? 'Another channel has this name.' : '';
};

const firstSources = [
    {key: 'home-assistant', name: 'Home Assistant', about: 'Pair it with a code'},
    {key: 'service', name: 'A webhook, MQTT or a feed', about: 'Pick one and choose its channel'},
    {key: 'none', name: 'Nothing yet', about: 'Skip this for now'},
];

const message = (error: unknown) => {
    const response = (error as AxiosError<{errorDescription?: string}>).response;
    if (response?.status === 429) return 'Too many tries. Wait a few minutes and try again.';
    return response?.data?.errorDescription || 'Monita couldn’t save that. Try again.';
};

const Choice = ({
    control,
    name,
    about,
}: {
    control: React.ReactNode;
    name: string;
    about: string;
}) => (
    <Box
        component="label"
        sx={{
            display: 'flex',
            alignItems: 'center',
            gap: 1,
            minHeight: 64,
            px: 1,
            border: 1,
            borderColor: 'divider',
            borderRadius: '18px',
            cursor: 'pointer',
        }}>
        {control}
        <Box>
            <Typography sx={{fontWeight: 700}}>{name}</Typography>
            <Typography color="textSecondary">{about}</Typography>
        </Box>
    </Box>
);

const SetupWizard = observer(
    ({onFinish, ...appearance}: {onFinish: VoidFunction} & AppearanceProps) => {
        const {appStore, currentUser} = useStores();
        const [step, setStepState] = React.useState(() =>
            currentUser.loggedIn ? Number(window.sessionStorage.getItem(progressKey)) || 1 : 1
        );
        const [busy, setBusy] = React.useState(false);
        const [error, setError] = React.useState('');
        const [code, setCode] = React.useState('');
        const [username, setUsername] = React.useState('');
        const [password, setPassword] = React.useState('');
        const [address, setAddress] = React.useState(config.get('url').replace(/\/$/, ''));
        const [channels, setChannels] = React.useState(loadChannels);
        const [namesChecked, setNamesChecked] = React.useState(false);
        const [source, setSource] = React.useState('home-assistant');
        const pair = usePairing(step === 5 && currentUser.loggedIn);

        const setStep = (value: number) => {
            window.sessionStorage.setItem(progressKey, String(value));
            setError('');
            setStepState(value);
        };

        const run = async (action: () => Promise<void>) => {
            if (busy) return;
            setBusy(true);
            setError('');
            try {
                await action();
            } catch (failure) {
                setError(message(failure));
            } finally {
                setBusy(false);
            }
        };

        const createOwner = async () => {
            await axios.create().post(api('setup'), {
                code,
                username: username.trim(),
                password,
                publicUrl: address,
            });
            window.sessionStorage.setItem(progressKey, '2');
            const result = await currentUser.login(username.trim(), password);
            setPassword('');
            if (result.success) setStep(2);
            else onFinish();
        };

        const saveAddress = async () => {
            await axios.put(api('admin/public-url'), {url: address});
            setStep(3);
        };

        const saveChannels = (value: ChannelChoices) => {
            window.sessionStorage.setItem(channelsKey, JSON.stringify(value));
            setChannels(value);
        };

        const changeChannel = (key: string, change: Partial<ChannelChoice>) =>
            saveChannels({...channels, [key]: {...channels[key], ...change}});

        const createChannels = async () => {
            let current = channels;
            const update = (key: string, change: Partial<ChannelChoice>) => {
                current = {...current, [key]: {...current[key], ...change}};
                saveChannels(current);
            };
            for (const item of starters) {
                const {on, id} = current[item.key];
                const name = current[item.key].name.trim();
                if (!on) {
                    if (id) {
                        await axios.delete(api(`application/${id}`));
                        update(item.key, {id: undefined});
                    }
                    continue;
                }
                const params = {name, description: item.about, ...item.params};
                if (id) {
                    await axios.put(api(`application/${id}`), params);
                    update(item.key, {name});
                } else {
                    const {data} = await axios.post<{id: number}>(api('application'), params);
                    update(item.key, {name, id: data.id});
                }
            }
            await appStore.refresh();
            setStep(4);
        };

        const finishPhone = async () => {
            const app = appStore.getItems()[0];
            if (app) {
                await axios.post(api('message'), {
                    appid: app.id,
                    title: 'It works.',
                    message: 'This came from your own server.',
                    priority: 5,
                });
            }
            setStep(6);
        };

        const finish = () => {
            onFinish();
            window.location.hash =
                source === 'home-assistant'
                    ? '#/connections?add=home-assistant'
                    : source === 'service'
                      ? '#/integrations'
                      : '#/';
        };

        const next = () => {
            if (step === 1) return void run(createOwner);
            if (step === 2) return void run(saveAddress);
            if (step === 3) {
                setNamesChecked(true);
                if (starters.some((item) => nameProblem(channels, item.key))) return;
                return void run(createChannels);
            }
            if (step === 4) return setStep(5);
            if (step === 5) return void run(finishPhone);
            finish();
        };

        const heading = (title: string, text: string) => (
            <Box sx={{mb: 3}}>
                <Typography variant="h4" component="h1" sx={{textWrap: 'balance'}}>
                    {title}
                </Typography>
                <Typography color="textSecondary" sx={{fontSize: '1.05rem', mt: 1, maxWidth: 480}}>
                    {text}
                </Typography>
            </Box>
        );

        const phoneConnected = Boolean(pair.status?.used);

        return (
            <Box
                id="setup-wizard"
                sx={{
                    minHeight: '100vh',
                    bgcolor: (theme) => theme.monita.nav,
                    px: 2,
                    py: {xs: 3, sm: 5},
                    display: 'flex',
                    flexDirection: 'column',
                    alignItems: 'center',
                }}>
                <Logo width={200} />
                <Stack
                    direction="row"
                    spacing={2}
                    sx={{width: '100%', maxWidth: 760, alignItems: 'center', mt: 3.5, mb: 1.5}}>
                    <Typography sx={{fontWeight: 700, whiteSpace: 'nowrap'}}>
                        {step > 5 ? 'All done' : `Step ${step} of 5`}
                    </Typography>
                    <LinearProgress
                        variant="determinate"
                        aria-label="Setup progress"
                        value={Math.min(step, 5) * 20}
                        sx={{flex: 1, height: 6, borderRadius: 3}}
                    />
                </Stack>
                <Box
                    component="form"
                    onSubmit={(event) => {
                        event.preventDefault();
                        next();
                    }}
                    sx={{
                        width: '100%',
                        maxWidth: 760,
                        bgcolor: 'background.default',
                        borderRadius: '30px 30px 30px 8px',
                        p: {xs: 2.5, sm: 5},
                    }}>
                    {step === 1 && (
                        <>
                            {heading(
                                'Create the owner account',
                                'This account runs the server. You can add everyone else later.'
                            )}
                            <Stack spacing={2.5}>
                                <TextField
                                    id="setup-code"
                                    label="Setup code"
                                    value={code}
                                    autoFocus
                                    required
                                    autoComplete="off"
                                    onChange={(event) => setCode(event.target.value)}
                                    helperText="Monita prints it in the server log. With Docker, run: docker compose logs monita"
                                />
                                <TextField
                                    id="setup-username"
                                    label="Username"
                                    value={username}
                                    required
                                    autoComplete="username"
                                    onChange={(event) => setUsername(event.target.value)}
                                />
                                <TextField
                                    id="setup-password"
                                    label="Password"
                                    type="password"
                                    value={password}
                                    required
                                    autoComplete="new-password"
                                    onChange={(event) => setPassword(event.target.value)}
                                    helperText="Choose a long one. You can add a passkey or two-step sign-in afterward."
                                />
                            </Stack>
                        </>
                    )}
                    {step === 2 && (
                        <>
                            {heading(
                                'How will people reach it?',
                                'Phones, browsers and Home Assistant all use this one address.'
                            )}
                            <TextField
                                id="setup-address"
                                label="Address"
                                type="url"
                                fullWidth
                                required
                                value={address}
                                onChange={(event) => setAddress(event.target.value)}
                                helperText={
                                    address.startsWith('https://')
                                        ? 'Use the address that works outside your network, if you have one.'
                                        : 'Without https, messages and sign-ins can be read by others on the network.'
                                }
                            />
                        </>
                    )}
                    {step === 3 && (
                        <>
                            {heading(
                                'Start with a few channels',
                                'Everything in Monita lands in a channel. Pick what fits and name them however you like. You can change this anytime.'
                            )}
                            <Stack spacing={1.5}>
                                {starters.map((item) => {
                                    const {on, name} = channels[item.key];
                                    const problem = namesChecked
                                        ? nameProblem(channels, item.key)
                                        : '';
                                    return (
                                        <Stack
                                            key={item.key}
                                            direction="row"
                                            spacing={1}
                                            sx={{
                                                alignItems: 'flex-start',
                                                border: 1,
                                                borderColor: 'divider',
                                                borderRadius: '18px',
                                                pl: 1,
                                                pr: 2,
                                                py: 1.5,
                                            }}>
                                            <Checkbox
                                                checked={on}
                                                slotProps={{
                                                    input: {
                                                        'aria-label': `Create ${name || 'channel'}`,
                                                    },
                                                }}
                                                onChange={() => changeChannel(item.key, {on: !on})}
                                            />
                                            <TextField
                                                id={`setup-channel-${item.key}`}
                                                size="small"
                                                fullWidth
                                                hiddenLabel
                                                value={name}
                                                error={Boolean(problem)}
                                                helperText={problem || item.about}
                                                onChange={(event) =>
                                                    changeChannel(item.key, {
                                                        name: event.target.value,
                                                        on: true,
                                                    })
                                                }
                                                slotProps={{
                                                    htmlInput: {
                                                        'aria-label': `Name for ${item.name}`,
                                                        maxLength: 60,
                                                    },
                                                    formHelperText: {
                                                        sx: {mx: 0, fontSize: '0.95rem'},
                                                    },
                                                }}
                                                sx={{'& input': {fontWeight: 700}}}
                                            />
                                        </Stack>
                                    );
                                })}
                            </Stack>
                        </>
                    )}
                    {step === 4 && (
                        <>
                            {heading(
                                'What should Monita hear from first?',
                                'You’ll set it up right after this. The rest are waiting under Connections.'
                            )}
                            <Stack spacing={1.5} role="radiogroup">
                                {firstSources.map((item) => (
                                    <Choice
                                        key={item.key}
                                        name={item.name}
                                        about={item.about}
                                        control={
                                            <Radio
                                                name="first-source"
                                                checked={source === item.key}
                                                onChange={() => setSource(item.key)}
                                            />
                                        }
                                    />
                                ))}
                            </Stack>
                        </>
                    )}
                    {step === 5 && (
                        <>
                            {heading(
                                'Put Monita on your phone',
                                'Scan the code with your phone’s camera. It opens Google Play if you need the app, then signs you in.'
                            )}
                            <PairingPanel target="phone" pair={pair} />
                        </>
                    )}
                    {step === 6 && (
                        <>
                            {heading('Monita is ready', 'Here is your first message.')}
                            <Bubble tone="attention" sx={{mb: 3}}>
                                <Typography variant="h5" component="p">
                                    It works.
                                </Typography>
                                <Typography>This came from your own server.</Typography>
                            </Bubble>
                            {[
                                'Owner account created',
                                `${appStore.getItems().length} channels ready`,
                            ].map((line) => (
                                <Stack
                                    key={line}
                                    direction="row"
                                    spacing={1.25}
                                    sx={{alignItems: 'center', mb: 1}}>
                                    <CheckCircle color="success" />
                                    <Typography sx={{fontWeight: 600}}>{line}</Typography>
                                </Stack>
                            ))}
                        </>
                    )}
                    {error && (
                        <Alert severity="error" sx={{mt: 2.5}}>
                            {error}
                        </Alert>
                    )}
                    <Stack direction="row" spacing={1} sx={{mt: 4}}>
                        {step > 2 && step < 6 && (
                            <Button variant="outlined" onClick={() => setStep(step - 1)}>
                                Back
                            </Button>
                        )}
                        <Button
                            id="setup-next"
                            type="submit"
                            variant="contained"
                            size="large"
                            disabled={busy}>
                            {step === 6
                                ? 'Open Monita'
                                : step === 5 && !phoneConnected
                                  ? 'Do this later'
                                  : 'Continue'}
                        </Button>
                    </Stack>
                </Box>
                <Box sx={{mt: 3}}>
                    <AppearancePicker {...appearance} />
                </Box>
            </Box>
        );
    }
);

export default SetupWizard;
