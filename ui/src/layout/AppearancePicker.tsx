import React from 'react';
import {ToggleButton, ToggleButtonGroup} from '@mui/material';
import {isThemeKey, ThemeKey} from './theme';

export interface AppearanceProps {
    currentTheme: ThemeKey;
    setCurrentTheme: (theme: ThemeKey) => void;
}

const AppearancePicker = ({currentTheme, setCurrentTheme}: AppearanceProps) => (
    <ToggleButtonGroup
        exclusive
        size="small"
        aria-label="Appearance"
        value={currentTheme}
        onChange={(_, value: string | null) => isThemeKey(value) && setCurrentTheme(value)}>
        <ToggleButton value="light">Light</ToggleButton>
        <ToggleButton value="dark">Dark</ToggleButton>
        <ToggleButton value="system">System</ToggleButton>
    </ToggleButtonGroup>
);

export default AppearancePicker;
