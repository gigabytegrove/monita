import React, {useState} from 'react';
import axios from 'axios';
import {Alert, Button, Divider, Stack, TextField, Typography} from '@mui/material';
import * as config from '../config';
import ConfirmDialog from '../common/ConfirmDialog';

interface TokenResponse {
    available: boolean;
    token?: string;
}

export const ChannelTokenSettings = ({channelId}: {channelId: number}) => {
    const [token, setToken] = useState('');
    const [visible, setVisible] = useState(false);
    const [busy, setBusy] = useState(false);
    const [unavailable, setUnavailable] = useState(false);
    const [importToken, setImportToken] = useState('');
    const [confirmRotation, setConfirmRotation] = useState(false);
    const [error, setError] = useState('');
    const [notice, setNotice] = useState('');

    const endpoint = `${config.get('url')}application/${channelId}`;

    const perform = async (operation: () => Promise<void>) => {
        setBusy(true);
        setError('');
        setNotice('');
        try {
            await operation();
        } catch {
            setError('Unable to complete the token operation. Please try again.');
        } finally {
            setBusy(false);
        }
    };

    const retrieve = async (): Promise<string> => {
        const response = await axios.get<TokenResponse>(`${endpoint}/token`);
        const value = response.data.token || '';
        setUnavailable(!response.data.available);
        setToken(value);
        return value;
    };

    const show = () =>
        perform(async () => {
            const value = await retrieve();
            setVisible(Boolean(value));
        });

    const copy = () =>
        perform(async () => {
            const value = await retrieve();
            if (!value) return;
            if (!navigator.clipboard) {
                setVisible(true);
                setNotice('Select the displayed token and copy it manually.');
                return;
            }
            try {
                await navigator.clipboard.writeText(value);
                setNotice('Channel token copied.');
            } catch {
                setVisible(true);
                setNotice('Select the displayed token and copy it manually.');
            }
        });

    const saveExisting = () =>
        perform(async () => {
            await axios.put(`${endpoint}/token`, {
                token: importToken.trim(),
            });
            setImportToken('');
            setUnavailable(false);
            setVisible(false);
            setToken('');
            setNotice('Existing token saved. Integrations remain unchanged.');
        });

    const rotate = () =>
        perform(async () => {
            const response = await axios.put(`${endpoint}/security`, {
                regenerateToken: true,
            });
            const value = response.data?.regenerateToken?.token;
            if (typeof value !== 'string' || !value) {
                throw new Error('Invalid token response');
            }
            setToken(value);
            setVisible(true);
            setUnavailable(false);
            setConfirmRotation(false);
            setNotice('New channel token generated.');
        });

    return (
        <Stack spacing={1.5}>
            <Divider />
            <Typography variant="subtitle1">Channel token</Typography>
            <Typography variant="body2" color="text.secondary">
                Reuse this token across alert sources and integrations.
            </Typography>

            <TextField
                className="channel-token-value"
                label="Channel token"
                type={visible ? 'text' : 'password'}
                value={visible ? token : '••••••••••••••••'}
                autoComplete="off"
                fullWidth
                slotProps={{input: {readOnly: true}}}
            />

            <Stack direction="row" spacing={1} useFlexGap sx={{flexWrap: 'wrap'}}>
                <Button
                    className="channel-token-toggle"
                    variant="outlined"
                    disabled={busy}
                    onClick={() => {
                        if (visible) {
                            setVisible(false);
                            setToken('');
                        } else {
                            void show();
                        }
                    }}>
                    {visible ? 'Hide token' : 'Show token'}
                </Button>
                <Button className="channel-token-copy" disabled={busy} onClick={() => void copy()}>
                    Copy token
                </Button>
                <Button color="error" disabled={busy} onClick={() => setConfirmRotation(true)}>
                    Regenerate token
                </Button>
            </Stack>

            {unavailable && (
                <Alert severity="info">
                    This token was issued before recoverable token storage was available. Existing
                    integrations still work. Import a saved copy below or explicitly regenerate it.
                </Alert>
            )}

            {unavailable && (
                <Stack spacing={1}>
                    <TextField
                        label="Existing channel token"
                        type="password"
                        autoComplete="off"
                        value={importToken}
                        onChange={(event) => setImportToken(event.target.value)}
                        fullWidth
                    />
                    <Button
                        variant="outlined"
                        disabled={busy || !importToken.trim()}
                        onClick={() => void saveExisting()}>
                        Save existing token
                    </Button>
                </Stack>
            )}

            {confirmRotation && (
                <ConfirmDialog
                    title="Regenerate Channel Token"
                    text="Regenerating this token immediately invalidates the previous token. Existing integrations must be updated."
                    fClose={() => setConfirmRotation(false)}
                    fOnSubmit={() => void rotate()}
                    requireElevated
                />
            )}

            {error && <Alert severity="error">{error}</Alert>}
            {notice && <Alert severity="success">{notice}</Alert>}
        </Stack>
    );
};
