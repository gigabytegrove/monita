import React from 'react';
import axios from 'axios';
import {Box, Button, Dialog, Stack, Typography} from '@mui/material';
import * as config from '../config';
import {IMessageAttachment} from '../types';

export const isImageAttachment = (attachment: IMessageAttachment): boolean =>
    (attachment.contentType || '').toLowerCase().startsWith('image/');

const attachmentUrl = (attachment: IMessageAttachment): string =>
    config.get('url') + attachment.url.replace(/^\//, '');

const readAsDataUrl = (blob: Blob): Promise<string> =>
    new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(String(reader.result));
        reader.onerror = () => reject(reader.error ?? new Error('The image could not be read'));
        reader.readAsDataURL(blob);
    });

const describeError = (error: unknown): string => {
    if (axios.isAxiosError(error)) {
        const status = error.response?.status;
        if (status === 404) return 'This image is no longer stored on the server.';
        if (status) return `The server returned HTTP ${status}.`;
        return 'The server could not be reached.';
    }
    return error instanceof Error ? error.message : 'The image could not be loaded.';
};

type LoadState =
    | {step: 'direct'}
    | {step: 'fetching'}
    | {step: 'embedded'; src: string}
    | {step: 'failed'; reason: string};

/**
 * Shows one stored image. The browser loads the original directly first. If that is
 * refused, the image is requested through the signed-in API connection and embedded
 * as base64. A failure always shows its reason instead of an empty space.
 */
const MessageImage = ({attachment}: {attachment: IMessageAttachment}) => {
    const url = attachmentUrl(attachment);
    const [state, setState] = React.useState<LoadState>({step: 'direct'});
    const [attempt, setAttempt] = React.useState(0);
    const [open, setOpen] = React.useState(false);
    const [actualSize, setActualSize] = React.useState(false);
    const mounted = React.useRef(true);

    React.useEffect(() => {
        mounted.current = true;
        return () => {
            mounted.current = false;
        };
    }, []);

    const embed = async () => {
        setState({step: 'fetching'});
        try {
            const response = await axios.get<Blob>(url, {responseType: 'blob'});
            if (!response.data.type.toLowerCase().startsWith('image/')) {
                throw new Error('The server did not return an image.');
            }
            const src = await readAsDataUrl(response.data);
            if (mounted.current) setState({step: 'embedded', src});
        } catch (error) {
            if (mounted.current) setState({step: 'failed', reason: describeError(error)});
        }
    };

    const onError = () => {
        if (state.step === 'direct') {
            void embed();
        } else {
            setState({step: 'failed', reason: 'The image data is damaged or not supported.'});
        }
    };

    const retry = () => {
        setAttempt((current) => current + 1);
        setState({step: 'direct'});
    };

    const close = () => {
        setOpen(false);
        setActualSize(false);
    };

    const frame = {
        display: 'block',
        width: '100%',
        p: 0,
        overflow: 'hidden',
        borderRadius: 1.5,
        border: 1,
        borderColor: 'divider',
        bgcolor: 'action.hover',
    };

    if (state.step === 'failed') {
        return (
            <Box role="alert" className="message-image-error" sx={{...frame, p: 1.5}}>
                <Typography variant="body2" sx={{fontWeight: 700, wordBreak: 'break-word'}}>
                    {attachment.filename} could not be shown
                </Typography>
                <Typography variant="caption" component="div" color="text.secondary">
                    {state.reason}
                </Typography>
                <Button size="small" onClick={retry}>
                    Retry
                </Button>
            </Box>
        );
    }

    if (state.step === 'fetching') {
        return (
            <Box sx={{...frame, p: 1.5}}>
                <Typography variant="body2" color="text.secondary">
                    Loading image…
                </Typography>
            </Box>
        );
    }

    const src = state.step === 'embedded' ? state.src : url;

    return (
        <>
            <Box
                component="button"
                type="button"
                onClick={() => setOpen(true)}
                aria-label={`Open ${attachment.filename}`}
                sx={{...frame, cursor: 'zoom-in'}}>
                <Box
                    key={attempt}
                    component="img"
                    className="message-image"
                    src={src}
                    alt={attachment.filename}
                    loading="lazy"
                    decoding="async"
                    onError={onError}
                    sx={{
                        display: 'block',
                        width: '100%',
                        minHeight: 80,
                        maxHeight: 420,
                        objectFit: 'contain',
                    }}
                />
            </Box>
            <Dialog open={open} onClose={close} fullScreen>
                <Stack
                    direction="row"
                    spacing={1}
                    sx={{alignItems: 'center', p: 1, borderBottom: 1, borderColor: 'divider'}}>
                    <Typography noWrap sx={{flex: 1, minWidth: 0, fontWeight: 700}}>
                        {attachment.filename}
                    </Typography>
                    <Button size="small" onClick={() => setActualSize((current) => !current)}>
                        {actualSize ? 'Fit to screen' : 'Full size'}
                    </Button>
                    <Button size="small" component="a" href={src} download={attachment.filename}>
                        Save
                    </Button>
                    <Button size="small" variant="contained" onClick={close}>
                        Close
                    </Button>
                </Stack>
                <Box sx={{flex: 1, minHeight: 0, overflow: 'auto', display: 'flex'}}>
                    <Box
                        component="img"
                        className="message-image-full"
                        src={src}
                        alt={attachment.filename}
                        sx={{
                            m: 'auto',
                            maxWidth: actualSize ? 'none' : '100%',
                            maxHeight: actualSize ? 'none' : '100%',
                            objectFit: 'contain',
                        }}
                    />
                </Box>
            </Dialog>
        </>
    );
};

const MessageImages = ({attachments}: {attachments?: IMessageAttachment[]}) => {
    const images = (attachments || []).filter(isImageAttachment);
    if (images.length === 0) return null;

    return (
        <Box
            sx={{
                display: 'grid',
                gridTemplateColumns:
                    images.length === 1
                        ? 'minmax(0, 1fr)'
                        : {xs: 'repeat(2, minmax(0, 1fr))', sm: 'repeat(3, minmax(0, 1fr))'},
                gap: 1,
                width: '100%',
                maxWidth: 720,
            }}>
            {images.map((attachment) => (
                <MessageImage key={attachment.id} attachment={attachment} />
            ))}
        </Box>
    );
};

export default MessageImages;
