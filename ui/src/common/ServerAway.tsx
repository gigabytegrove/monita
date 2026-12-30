import React from 'react';
import {Box, Button, Typography} from '@mui/material';
import CloudOff from '@mui/icons-material/CloudOff';
import Bubble from './Bubble';

/** Shown when Monita opens while its server can't be reached. Nobody was signed out. */
const ServerAway = ({message, retry}: {message: string; retry: VoidFunction}) => (
    <Box
        component="main"
        id="server-away"
        sx={{minHeight: '100vh', display: 'grid', placeItems: 'center', p: 2}}>
        <Bubble role="status" sx={{maxWidth: 460, p: {xs: 3, sm: 4}}}>
            <CloudOff color="primary" sx={{fontSize: 38, mb: 1}} />
            <Typography variant="h5" component="h1">
                Monita can’t reach your server
            </Typography>
            <Typography sx={{mt: 1}}>{message}</Typography>
            <Typography sx={{mt: 1}}>
                You don’t need to sign in again. This page opens by itself when the server is back.
            </Typography>
            <Button variant="contained" onClick={retry} sx={{mt: 2.5}}>
                Try again
            </Button>
        </Bubble>
    </Box>
);

export default ServerAway;
