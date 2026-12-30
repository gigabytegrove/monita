import React from 'react';
import {Box, useTheme} from '@mui/material';
import * as config from '../config';

/** The full Monita logo, with light lettering on dark backgrounds. */
const Logo = ({width = 172}: {width?: number}) => {
    const dark = useTheme().palette.mode === 'dark';
    const file = dark ? 'static/monita-logo-dark.svg' : 'static/monita-logo.svg?v=1.3.9';
    return (
        <Box
            component="img"
            src={config.get('url') + file}
            alt="Monita"
            sx={{width, maxWidth: '100%', height: 'auto', display: 'block'}}
        />
    );
};

export default Logo;
