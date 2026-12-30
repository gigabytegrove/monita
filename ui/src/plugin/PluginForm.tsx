import React from 'react';
import {
    Box,
    Button,
    FormControlLabel,
    IconButton,
    InputAdornment,
    MenuItem,
    Stack,
    Switch,
    TextField,
    Typography,
} from '@mui/material';
import Add from '@mui/icons-material/Add';
import DeleteOutline from '@mui/icons-material/DeleteOutlined';
import Visibility from '@mui/icons-material/Visibility';
import VisibilityOff from '@mui/icons-material/VisibilityOff';
import {IPluginField, IPluginValues, PluginValue} from '../types';

interface FieldProps {
    field: IPluginField;
    value: PluginValue | undefined;
    onChange: (value: PluginValue) => void;
}

const asRows = (value: PluginValue | undefined) =>
    (Array.isArray(value) ? value : []) as IPluginValues[];

const asLines = (value: PluginValue | undefined) =>
    typeof value === 'string' ? value : Array.isArray(value) ? value.join('\n') : '';

const emptyRow = (field: IPluginField): IPluginValues =>
    Object.fromEntries(
        (field.fields || []).map((column) => [column.key, column.type === 'switch' ? false : ''])
    );

/** Turns what was typed into what the server stores. */
export const toValues = (fields: IPluginField[], values: IPluginValues): IPluginValues =>
    Object.fromEntries(
        fields.map((field) => {
            const value = values[field.key];
            switch (field.type) {
                case 'number':
                    return [field.key, value === '' ? null : Number(value)];
                case 'lines':
                    return [
                        field.key,
                        asLines(value)
                            .split('\n')
                            .map((line) => line.trim())
                            .filter(Boolean),
                    ];
                case 'rows':
                    return [
                        field.key,
                        asRows(value).map((row) => toValues(field.fields || [], row)),
                    ];
                default:
                    return [field.key, value ?? ''];
            }
        })
    );

/** Names the first number that is empty or out of range. */
export const findMistake = (fields: IPluginField[], values: IPluginValues): string | undefined => {
    const wrong = fields.find((field) => {
        if (field.type !== 'number') return false;
        const text = String(values[field.key] ?? '').trim();
        const value = Number(text);
        const min = field.min ?? 0;
        return (
            !text ||
            !Number.isInteger(value) ||
            value < min ||
            (field.max !== undefined && value > field.max)
        );
    });
    return wrong && `${wrong.label}: enter a number from ${wrong.min ?? 0} to ${wrong.max}.`;
};

const SecretInput = ({field, value, onChange}: FieldProps) => {
    const [visible, setVisible] = React.useState(false);
    return (
        <TextField
            fullWidth
            name={field.key}
            label={field.label}
            helperText={field.help}
            type={visible ? 'text' : 'password'}
            autoComplete="new-password"
            value={value ?? ''}
            onChange={(event) => onChange(event.target.value)}
            slotProps={{
                input: {
                    endAdornment: (
                        <InputAdornment position="end">
                            <IconButton
                                aria-label={visible ? 'Hide' : 'Show'}
                                onClick={() => setVisible(!visible)}>
                                {visible ? <VisibilityOff /> : <Visibility />}
                            </IconButton>
                        </InputAdornment>
                    ),
                },
            }}
        />
    );
};

const RowsInput = ({field, value, onChange}: FieldProps) => {
    const rows = asRows(value);
    const change = (index: number, key: string, next: PluginValue) =>
        onChange(rows.map((row, at) => (at === index ? {...row, [key]: next} : row)));
    return (
        <Box role="group" aria-label={field.label}>
            <Typography sx={{fontWeight: 650}}>{field.label}</Typography>
            {field.help && (
                <Typography variant="body2" color="textSecondary">
                    {field.help}
                </Typography>
            )}
            <Stack spacing={1.5} sx={{mt: 1.5}}>
                {rows.map((row, index) => (
                    <Stack
                        key={index}
                        className="plugin-row"
                        direction={{xs: 'column', md: 'row'}}
                        spacing={1.25}
                        sx={{
                            alignItems: {md: 'center'},
                            pb: {xs: 1.5, md: 0},
                            borderBottom: {xs: 1, md: 0},
                            borderColor: 'divider',
                        }}>
                        {(field.fields || []).map((column) => (
                            <Box
                                key={column.key}
                                sx={{flex: column.type === 'switch' ? '0 0 auto' : 1}}>
                                <FieldInput
                                    field={column}
                                    value={row[column.key]}
                                    onChange={(next) => change(index, column.key, next)}
                                />
                            </Box>
                        ))}
                        <IconButton
                            aria-label={`Remove ${String(row.name || row.address || 'this line')}`}
                            onClick={() => onChange(rows.filter((_row, at) => at !== index))}
                            sx={{alignSelf: {xs: 'flex-end', md: 'center'}}}>
                            <DeleteOutline />
                        </IconButton>
                    </Stack>
                ))}
                <Button
                    variant="outlined"
                    startIcon={<Add />}
                    onClick={() => onChange([...rows, emptyRow(field)])}
                    sx={{alignSelf: 'flex-start'}}>
                    {field.addLabel || 'Add'}
                </Button>
            </Stack>
        </Box>
    );
};

const FieldInput = (props: FieldProps) => {
    const {field, value, onChange} = props;
    switch (field.type) {
        case 'rows':
            return <RowsInput {...props} />;
        case 'secret':
            return <SecretInput {...props} />;
        case 'switch':
            return (
                <Box>
                    <FormControlLabel
                        control={
                            <Switch
                                name={field.key}
                                checked={value === true}
                                onChange={(event) => onChange(event.target.checked)}
                            />
                        }
                        label={field.label}
                    />
                    {field.help && (
                        <Typography variant="body2" color="textSecondary">
                            {field.help}
                        </Typography>
                    )}
                </Box>
            );
        case 'select':
            return (
                <TextField
                    select
                    fullWidth
                    name={field.key}
                    label={field.label}
                    helperText={field.help}
                    value={value ?? ''}
                    onChange={(event) => onChange(event.target.value)}>
                    {(field.options || []).map((option) => (
                        <MenuItem key={option.value} value={option.value}>
                            {option.label}
                        </MenuItem>
                    ))}
                </TextField>
            );
        case 'lines':
            return (
                <TextField
                    fullWidth
                    multiline
                    minRows={2}
                    maxRows={12}
                    name={field.key}
                    label={field.label}
                    placeholder={field.placeholder}
                    helperText={field.help}
                    value={asLines(value)}
                    onChange={(event) => onChange(event.target.value)}
                />
            );
        default:
            return (
                <TextField
                    fullWidth
                    name={field.key}
                    label={field.label}
                    placeholder={field.placeholder}
                    helperText={field.help}
                    type={field.type === 'number' ? 'number' : 'text'}
                    value={value ?? ''}
                    onChange={(event) => onChange(event.target.value)}
                    slotProps={
                        field.type === 'number'
                            ? {htmlInput: {min: field.min ?? 0, max: field.max, step: 1}}
                            : undefined
                    }
                />
            );
    }
};

interface Props {
    fields: IPluginField[];
    values: IPluginValues;
    onChange: (values: IPluginValues) => void;
}

/** The settings of a plugin. The server describes the fields. */
const PluginForm = ({fields, values, onChange}: Props) => (
    <Box
        sx={{
            display: 'grid',
            gap: 2.5,
            gridTemplateColumns: {xs: '1fr', sm: '1fr 1fr'},
            alignItems: 'start',
        }}>
        {fields.map((field) => (
            <Box
                key={field.key}
                sx={{
                    gridColumn: ['number', 'switch', 'select'].includes(field.type)
                        ? 'auto'
                        : '1 / -1',
                }}>
                <FieldInput
                    field={field}
                    value={values[field.key]}
                    onChange={(value) => onChange({...values, [field.key]: value})}
                />
            </Box>
        ))}
    </Box>
);

export default PluginForm;
