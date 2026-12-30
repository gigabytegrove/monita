import React from 'react';
import {Box, BoxProps} from '@mui/material';

type Tone = 'attention' | 'plain' | 'warning';

/** Monita's message shape: the square corner points at whoever is speaking. */
const Bubble = ({tone = 'plain', sx, ...rest}: BoxProps & {tone?: Tone}) => (
    <Box
        {...rest}
        sx={[
            (theme) => ({
                borderRadius: '22px 22px 22px 6px',
                p: {xs: 2, sm: 2.5},
                bgcolor: theme.monita[tone],
                minWidth: 0,
            }),
            ...(Array.isArray(sx) ? sx : [sx]),
        ]}
    />
);

export default Bubble;
