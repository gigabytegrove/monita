import React from 'react';
import {
    Accordion,
    AccordionDetails,
    AccordionSummary,
    Box,
    Button,
    FormControlLabel,
    Stack,
    Switch,
    Typography,
} from '@mui/material';
import CheckCircleOutlined from '@mui/icons-material/CheckCircleOutlined';
import ErrorOutline from '@mui/icons-material/ErrorOutlineOutlined';
import ExpandMore from '@mui/icons-material/ExpandMore';
import Schedule from '@mui/icons-material/Schedule';
import {AxiosError} from 'axios';
import {observer} from 'mobx-react-lite';
import {Link} from 'react-router';
import Bubble from '../common/Bubble';
import CopyableSecret from '../common/CopyableSecret';
import DefaultPage from '../common/DefaultPage';
import LoadingSpinner from '../common/LoadingSpinner';
import SurfaceCard from '../common/SurfaceCard';
import * as config from '../config';
import {useStores} from '../stores';
import {IPlugin, IPluginPanel, IPluginValues, PluginTone} from '../types';
import PluginForm, {findMistake, toValues} from './PluginForm';

const toneIcon: Record<PluginTone, React.ReactNode> = {
    ok: <CheckCircleOutlined color="success" fontSize="small" aria-label="Fine" />,
    problem: <ErrorOutline color="error" fontSize="small" aria-label="Problem" />,
    waiting: <Schedule color="disabled" fontSize="small" aria-label="Waiting" />,
};

interface Props {
    plugin: IPlugin;
    /** The YAML editor and technical details. */
    advanced: React.ReactNode;
    refreshAdvanced: () => Promise<void>;
}

/** Settings and live status of a plugin that is part of Monita. */
const BuiltInPlugin = observer(({plugin, advanced, refreshAdvanced}: Props) => {
    const {pluginStore} = useStores();
    const [panel, setPanel] = React.useState<IPluginPanel>();
    const [values, setValues] = React.useState<IPluginValues>({});
    const [changed, setChanged] = React.useState(false);
    const [busy, setBusy] = React.useState(false);
    const [mistake, setMistake] = React.useState<string>();
    const {id, enabled} = plugin;

    const load = React.useCallback(
        async (withValues: boolean) => {
            const next = await pluginStore.requestPanel(id);
            setPanel(next);
            if (withValues) {
                setValues(next.values);
                setChanged(false);
            }
        },
        [id]
    );

    React.useEffect(() => void load(true).catch(() => undefined), [load]);
    React.useEffect(() => {
        if (!enabled) return;
        // Only the status is refreshed, so nothing you are typing is lost.
        const timer = window.setInterval(() => void load(false).catch(() => undefined), 5000);
        return () => window.clearInterval(timer);
    }, [load, enabled]);

    if (!panel) return <LoadingSpinner />;

    const toggle = async () => {
        await pluginStore.changeEnabledState(id, !enabled);
        await load(false);
    };

    const work = async (task: () => Promise<void>) => {
        setBusy(true);
        setMistake(undefined);
        try {
            await task();
        } catch (error) {
            const response = (error as AxiosError<{errorDescription?: string}>).response;
            setMistake(response?.data?.errorDescription || 'That did not work. Try again.');
        } finally {
            setBusy(false);
        }
    };

    const save = async () => {
        const wrong = findMistake(panel.fields, values);
        if (wrong) {
            setMistake(wrong);
            return false;
        }
        const next = await pluginStore.savePanel(id, toValues(panel.fields, values));
        setPanel(next);
        setValues(next.values);
        setChanged(false);
        await refreshAdvanced();
        return true;
    };

    const {status} = panel;
    const address = panel.webhookPath
        ? `${config.get('url')}plugin/${id}/custom/${plugin.token}/${panel.webhookPath}`
        : undefined;

    return (
        <DefaultPage
            title={plugin.name}
            description={plugin.description}
            maxWidth={920}
            rightControl={
                <FormControlLabel
                    control={
                        <Switch
                            id="plugin-enabled"
                            checked={enabled}
                            disabled={busy}
                            onChange={() => void work(toggle)}
                        />
                    }
                    label={enabled ? 'On' : 'Off'}
                />
            }>
            {enabled && (
                <Bubble
                    id="plugin-status"
                    aria-live="polite"
                    tone={status.tone === 'problem' ? 'warning' : 'plain'}>
                    <Stack
                        direction={{xs: 'column', sm: 'row'}}
                        spacing={1.5}
                        sx={{alignItems: {sm: 'center'}}}>
                        <Typography variant="h6" component="h2" sx={{flex: 1}}>
                            {status.text}
                        </Typography>
                        <Stack direction="row" spacing={1}>
                            {plugin.applicationId > 0 && (
                                <Button component={Link} to={`/messages/${plugin.applicationId}`}>
                                    Open its channel
                                </Button>
                            )}
                            {panel.canCheck && (
                                <Button
                                    variant="outlined"
                                    disabled={busy}
                                    onClick={() =>
                                        void work(async () => {
                                            await pluginStore.checkNow(id);
                                            await new Promise((done) => setTimeout(done, 1500));
                                            await load(false);
                                        })
                                    }>
                                    Check now
                                </Button>
                            )}
                        </Stack>
                    </Stack>
                    {status.items.length > 0 && (
                        <Stack
                            component="ul"
                            spacing={1}
                            sx={{
                                listStyle: 'none',
                                p: 0,
                                m: 0,
                                mt: 2,
                                maxHeight: 420,
                                overflowY: 'auto',
                            }}>
                            {status.items.map((item, index) => (
                                <Stack
                                    component="li"
                                    key={`${index}-${item.title}`}
                                    direction="row"
                                    spacing={1.25}>
                                    <Box sx={{pt: 0.25}}>{toneIcon[item.tone]}</Box>
                                    <Box sx={{minWidth: 0, overflowWrap: 'anywhere'}}>
                                        <Typography sx={{fontWeight: 650}}>{item.title}</Typography>
                                        {item.detail && (
                                            <Typography variant="body2" color="textSecondary">
                                                {item.detail}
                                            </Typography>
                                        )}
                                    </Box>
                                </Stack>
                            ))}
                        </Stack>
                    )}
                </Bubble>
            )}
            {(panel.steps.length > 0 || address) && (
                <SurfaceCard title={address ? 'How to connect it' : 'Good to know'}>
                    <Stack spacing={2}>
                        <Box
                            component={address ? 'ol' : 'ul'}
                            sx={{m: 0, pl: 2.75, '& li + li': {mt: 0.75}}}>
                            {panel.steps.map((step) => (
                                <Typography
                                    component="li"
                                    key={step}
                                    sx={{overflowWrap: 'anywhere'}}>
                                    {step}
                                </Typography>
                            ))}
                        </Box>
                        {address && (
                            <Box id="plugin-address">
                                <Typography sx={{fontWeight: 650}}>Private address</Typography>
                                <Typography variant="body2" color="textSecondary">
                                    Anyone who has it can send messages here, so treat it like a
                                    password.
                                </Typography>
                                <CopyableSecret
                                    value={address}
                                    style={{
                                        display: 'flex',
                                        alignItems: 'center',
                                        overflowWrap: 'anywhere',
                                    }}
                                />
                            </Box>
                        )}
                    </Stack>
                </SurfaceCard>
            )}
            <SurfaceCard title="Settings">
                <Box
                    component="form"
                    id="plugin-form"
                    noValidate
                    onSubmit={(event: React.FormEvent) => {
                        event.preventDefault();
                        void work(async () => {
                            await save();
                        });
                    }}>
                    <PluginForm
                        fields={panel.fields}
                        values={values}
                        onChange={(next) => {
                            setValues(next);
                            setChanged(true);
                            setMistake(undefined);
                        }}
                    />
                    {mistake && (
                        <Typography role="alert" color="error" sx={{mt: 2.5, fontWeight: 600}}>
                            {mistake}
                        </Typography>
                    )}
                    <Stack direction="row" spacing={1.25} sx={{mt: 3}}>
                        {!enabled && (
                            <Button
                                id="save-and-turn-on"
                                variant="contained"
                                disabled={busy}
                                onClick={() =>
                                    void work(async () => {
                                        if (await save()) await toggle();
                                    })
                                }>
                                Save and turn on
                            </Button>
                        )}
                        <Button
                            id="save-plugin"
                            type="submit"
                            variant={enabled ? 'contained' : 'outlined'}
                            disabled={busy || !changed}>
                            Save
                        </Button>
                    </Stack>
                </Box>
            </SurfaceCard>
            <Accordion
                variant="outlined"
                disableGutters
                sx={{borderRadius: 3, '&::before': {display: 'none'}}}
                slotProps={{transition: {unmountOnExit: true}}}
                onChange={(_event, open) => {
                    // The editor may have changed the settings, or the form the editor.
                    void (open ? refreshAdvanced() : load(!changed));
                }}>
                <AccordionSummary expandIcon={<ExpandMore />}>
                    <Typography sx={{fontWeight: 650}}>Edit as YAML, and plugin details</Typography>
                </AccordionSummary>
                <AccordionDetails>
                    <Stack spacing={2.5}>{advanced}</Stack>
                </AccordionDetails>
            </Accordion>
        </DefaultPage>
    );
});

export default BuiltInPlugin;
