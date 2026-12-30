import React from 'react';
import {
    Box,
    Button,
    Dialog,
    DialogContent,
    DialogTitle,
    IconButton,
    Stack,
    Typography,
} from '@mui/material';
import Close from '@mui/icons-material/Close';
import {Link} from 'react-router';
import PairingPanel, {PairTarget, usePairing} from './PairingPanel';

export type ConnectTarget = PairTarget | 'other';

interface Props {
    admin: boolean;
    initial?: ConnectTarget;
    onClose: VoidFunction;
}

const targets: [ConnectTarget, string][] = [
    ['phone', 'Phone'],
    ['chrome', 'Chrome'],
    ['home-assistant', 'Home Assistant'],
    ['other', 'Something else'],
];

const ConnectDialog = ({admin, initial = 'phone', onClose}: Props) => {
    const [target, setTarget] = React.useState<ConnectTarget>(initial);
    const pair = usePairing(true);

    return (
        <Dialog open onClose={onClose} fullWidth maxWidth="md" id="connect-dialog">
            <DialogTitle sx={{display: 'flex', alignItems: 'center', fontSize: '1.6rem', pb: 1}}>
                <Box sx={{flex: 1}}>Add a connection</Box>
                <IconButton aria-label="Close" onClick={onClose}>
                    <Close />
                </IconButton>
            </DialogTitle>
            <DialogContent>
                <Stack
                    direction="row"
                    spacing={1}
                    useFlexGap
                    role="group"
                    aria-label="What are you adding?"
                    sx={{flexWrap: 'wrap', mb: 3.5}}>
                    {targets.map(([key, label]) => (
                        <Button
                            key={key}
                            aria-pressed={target === key}
                            variant={target === key ? 'contained' : 'outlined'}
                            onClick={() => setTarget(key)}>
                            {label}
                        </Button>
                    ))}
                </Stack>
                {target === 'other' ? (
                    <Stack spacing={2} sx={{alignItems: 'flex-start'}}>
                        <Typography sx={{fontSize: '1.05rem', maxWidth: 560}}>
                            {admin
                                ? 'Webhooks, MQTT, syslog, calendars, feeds and email each feed a channel you choose. Plugins watch websites, containers, weather and more. Your own software can also use the API with its own key.'
                                : 'Webhooks, MQTT, feeds and API keys are set up by an administrator of this server.'}
                        </Typography>
                        {admin && (
                            <Stack direction="row" spacing={1} useFlexGap sx={{flexWrap: 'wrap'}}>
                                <Button component={Link} to="/integrations" variant="contained">
                                    Set up a service
                                </Button>
                                <Button component={Link} to="/plugins" variant="outlined">
                                    Turn on a plugin
                                </Button>
                                <Button component={Link} to="/system" variant="outlined">
                                    Create an API key
                                </Button>
                            </Stack>
                        )}
                    </Stack>
                ) : (
                    <>
                        <PairingPanel target={target} pair={pair} />
                        <Typography
                            color="textSecondary"
                            sx={{mt: 3.5, pt: 2, borderTop: 1, borderColor: 'divider'}}>
                            The code signs in as you. It works once and expires in 10 minutes.
                        </Typography>
                    </>
                )}
            </DialogContent>
        </Dialog>
    );
};

export default ConnectDialog;
