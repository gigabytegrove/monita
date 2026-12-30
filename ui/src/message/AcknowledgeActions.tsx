import React from 'react';
import {Button, Stack} from '@mui/material';

interface Props {
    acknowledged: boolean;
    onAcknowledge: VoidFunction;
    onArchive?: VoidFunction;
    /** For routine messages that rarely need an answer. */
    quiet?: boolean;
    children?: React.ReactNode;
}

/**
 * Acknowledging says "I have this". The next thing people want is to put the
 * message away, so Archive takes over as the main button right where they are.
 */
const AcknowledgeActions = ({acknowledged, onAcknowledge, onArchive, quiet, children}: Props) => (
    <Stack direction="row" spacing={1} useFlexGap sx={{flexWrap: 'wrap'}}>
        {acknowledged ? (
            <>
                {onArchive && (
                    <Button variant="contained" className="archive" onClick={onArchive}>
                        Archive
                    </Button>
                )}
                <Button className="undo-acknowledge" onClick={onAcknowledge}>
                    Undo acknowledge
                </Button>
            </>
        ) : (
            <Button
                variant={quiet ? 'text' : 'contained'}
                className="acknowledge"
                onClick={onAcknowledge}>
                Acknowledge
            </Button>
        )}
        {children}
    </Stack>
);

export default AcknowledgeActions;
