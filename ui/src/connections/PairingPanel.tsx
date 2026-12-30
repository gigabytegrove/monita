import React from 'react';
import axios from 'axios';
import qrcode from 'qrcode-generator';
import {Box, Button, Stack, Typography} from '@mui/material';
import CheckCircle from '@mui/icons-material/CheckCircle';
import Bubble from '../common/Bubble';
import * as config from '../config';
import {IPairingCode, IPairingStatus} from '../types';

export type PairTarget = 'phone' | 'chrome' | 'home-assistant';

const steps: Record<PairTarget, string[]> = {
    phone: [
        'Point your phone’s camera at the code.',
        'Get Monita from Google Play if it asks.',
        'Check the server name and tap Connect.',
    ],
    chrome: [
        'Add Monita for Chrome to your browser.',
        'Click the Monita icon in the toolbar.',
        'Enter this address and code.',
    ],
    'home-assistant': [
        'In Home Assistant, open Settings, then Devices and services.',
        'Choose Add integration and pick Monita.',
        'Enter this address and code.',
    ],
};

const isLocalOnly = (address: string) => /^https?:\/\/(localhost|127\.|\[::1\])/.test(address);

export const QrCode = ({value, size = 260}: {value: string; size?: number}) => {
    const path = React.useMemo(() => {
        const code = qrcode(0, 'M');
        code.addData(value);
        code.make();
        const count = code.getModuleCount();
        let d = '';
        for (let row = 0; row < count; row++) {
            for (let col = 0; col < count; col++) {
                if (code.isDark(row, col)) d += `M${col + 4} ${row + 4}h1v1h-1z`;
            }
        }
        return {d, size: count + 8};
    }, [value]);
    return (
        <Box
            component="svg"
            role="img"
            aria-label="QR code that connects a phone to this server"
            viewBox={`0 0 ${path.size} ${path.size}`}
            shapeRendering="crispEdges"
            sx={{
                width: size,
                maxWidth: '100%',
                display: 'block',
                bgcolor: '#FFFFFF',
                borderRadius: 4,
            }}>
            <path d={path.d} fill="#111B30" />
        </Box>
    );
};

/** Creates a one-time code, shows it, and notices when it has been used. */
export const usePairing = (enabled: boolean) => {
    const [pairing, setPairing] = React.useState<IPairingCode>();
    const [status, setStatus] = React.useState<IPairingStatus>();
    const [failed, setFailed] = React.useState(false);
    const [round, setRound] = React.useState(0);

    React.useEffect(() => {
        if (!enabled) return;
        let current = true;
        let used = false;
        let id: number | undefined;
        let timer: number | undefined;
        setPairing(undefined);
        setStatus(undefined);
        setFailed(false);
        const api = config.get('url') + 'pairing';
        const cancel = () => {
            if (id && !used) void axios.delete(`${api}/${id}`).catch(() => undefined);
        };
        axios
            .post<IPairingCode>(api)
            .then(({data}) => {
                id = data.id;
                if (!current) {
                    cancel();
                    return;
                }
                setPairing(data);
                timer = window.setInterval(async () => {
                    try {
                        const response = await axios.get<IPairingStatus>(`${api}/${data.id}`);
                        if (!current) return;
                        used = response.data.used;
                        setStatus(response.data);
                        if (response.data.used || response.data.expired) {
                            window.clearInterval(timer);
                        }
                    } catch {
                        // The next check tries again.
                    }
                }, 2000);
            })
            .catch(() => current && setFailed(true));
        return () => {
            current = false;
            window.clearInterval(timer);
            cancel();
        };
    }, [enabled, round]);

    const address = (pairing?.publicUrl || config.get('url')).replace(/\/$/, '');
    return {pairing, status, failed, address, renew: () => setRound((value) => value + 1)};
};

const PairingPanel = ({
    target,
    pair,
}: {
    target: PairTarget;
    pair: ReturnType<typeof usePairing>;
}) => {
    const {pairing, status, failed, address, renew} = pair;

    if (status?.used) {
        return (
            <Bubble tone="attention" role="status">
                <Stack direction="row" spacing={1.5} sx={{alignItems: 'center'}}>
                    <CheckCircle color="success" sx={{fontSize: 34}} />
                    <Box>
                        <Typography variant="h6">{status.clientName} is connected</Typography>
                        <Typography>It now shows up under Connections.</Typography>
                    </Box>
                </Stack>
                <Button variant="outlined" sx={{mt: 2}} onClick={renew}>
                    Connect another
                </Button>
            </Bubble>
        );
    }
    if (failed || status?.expired) {
        return (
            <Bubble tone="warning" role="status">
                <Typography variant="h6">
                    {failed ? 'Monita couldn’t make a code' : 'That code expired'}
                </Typography>
                <Typography sx={{mb: 2}}>
                    {failed
                        ? 'Check your connection to the server.'
                        : 'Codes last 10 minutes to keep your server safe.'}
                </Typography>
                <Button variant="contained" onClick={renew}>
                    Get a new code
                </Button>
            </Bubble>
        );
    }
    return (
        <Stack direction={{xs: 'column', sm: 'row'}} spacing={4} sx={{alignItems: 'center'}}>
            <Box sx={{flex: 1, width: '100%'}}>
                <Box component="ol" sx={{m: 0, pl: 2.75, '& li': {mb: 1.25, fontSize: '1.05rem'}}}>
                    {steps[target].map((step) => (
                        <li key={step}>{step}</li>
                    ))}
                </Box>
                {target === 'phone' && pairing && (
                    <Typography color="textSecondary" sx={{mt: 1}}>
                        No camera? In the app, type <strong>{address}</strong> and{' '}
                        <strong>{pairing.code}</strong>.
                    </Typography>
                )}
                {isLocalOnly(address) && (
                    <Typography color="warning" sx={{mt: 1.5}}>
                        Other devices can’t reach {address}. Open Monita at the address they should
                        use, then try again.
                    </Typography>
                )}
            </Box>
            {target === 'phone' ? (
                <Box sx={{width: 260, height: 260}}>
                    {pairing && <QrCode value={`${address}/pair#${pairing.code}`} />}
                </Box>
            ) : (
                <Bubble tone="attention" sx={{textAlign: 'center', width: {xs: '100%', sm: 300}}}>
                    <Typography
                        id="pairing-code"
                        sx={{fontSize: '2.1rem', fontWeight: 800, letterSpacing: '0.03em'}}>
                        {pairing?.code || '····-····'}
                    </Typography>
                    <Typography sx={{overflowWrap: 'anywhere'}}>{address}</Typography>
                </Bubble>
            )}
        </Stack>
    );
};

export default PairingPanel;
