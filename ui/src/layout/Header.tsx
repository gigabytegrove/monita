import React from 'react';
import {Box, IconButton} from '@mui/material';
import MenuIcon from '@mui/icons-material/Menu';
import {Link} from 'react-router';
import Logo from '../common/Logo';
import AccountMenu, {AccountMenuProps} from './AccountMenu';

/** The top bar on small screens. Larger screens keep all of this in the navigation. */
const Header = ({
    setNavOpen,
    ...account
}: AccountMenuProps & {setNavOpen: (o: boolean) => void}) => (
    <Box
        component="header"
        sx={{
            position: 'sticky',
            top: 0,
            zIndex: (theme) => theme.zIndex.appBar,
            display: 'grid',
            gridTemplateColumns: '48px 1fr 48px',
            alignItems: 'center',
            minHeight: 60,
            px: 1,
            bgcolor: (theme) => theme.monita.nav,
        }}>
        <IconButton aria-label="Open navigation" onClick={() => setNavOpen(true)}>
            <MenuIcon />
        </IconButton>
        <Box component={Link} to="/" aria-label="Monita home" sx={{justifySelf: 'center'}}>
            <Logo width={150} />
        </Box>
        <AccountMenu compact {...account} />
    </Box>
);

export default Header;
