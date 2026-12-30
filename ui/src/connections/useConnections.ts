import React from 'react';
import axios from 'axios';
import * as config from '../config';
import {
    IApplication,
    ICalendarMonitor,
    IEmailGateway,
    IHomeAssistantIntegration,
    IPlugin,
    IMQTTIntegration,
    IRSSMonitor,
    ISMTPRoute,
    ISyslogRoute,
    IWebhookRoute,
} from '../types';

export type SourceKind =
    'home-assistant' | 'webhook' | 'mqtt' | 'syslog' | 'calendar' | 'rss' | 'email' | 'plugin';

export interface Source {
    key: string;
    kind: SourceKind;
    name: string;
    channelId: number;
    channel: string;
    state: 'ok' | 'problem' | 'off';
    status: string;
    lastHeard?: string;
    problem?: string;
    /** Where to set it up. */
    page: string;
}

export interface ApiApp {
    id: number;
    name: string;
    scopes: string;
    allowedApplicationIds?: string;
    enabled: boolean;
    lastUsedAt?: string;
}

interface Connected {
    name: string;
    id: number;
    enabled: boolean;
    status?: string;
    lastError?: string;
    lastErrorAt?: string;
}

const failing = ['error', 'failed', 'disconnected', 'reconnecting', 'degraded'];

const health = (item: Connected, good: string): Pick<Source, 'state' | 'status' | 'problem'> => {
    if (!item.enabled) return {state: 'off', status: 'Turned off'};
    if (failing.includes((item.status || '').toLowerCase())) {
        return {
            state: 'problem',
            status: item.status?.toLowerCase() === 'reconnecting' ? 'Reconnecting' : 'Not working',
            problem: item.lastError,
        };
    }
    return {state: 'ok', status: good};
};

const get = <T>(path: string) =>
    axios.get<T[]>(config.get('url') + path).then(({data}) => data || []);

export const loadSources = async (apps: IApplication[]): Promise<Source[]> => {
    const channel = (id: number) => apps.find((app) => app.id === id)?.name || 'Unknown channel';
    const base = (kind: SourceKind, item: Connected, channelId: number) => ({
        key: `${kind}-${item.id}`,
        kind,
        name: item.name,
        channelId,
        channel: channel(channelId),
        page: '/integrations',
    });
    const [ha, webhooks, mqtt, syslog, calendars, rss, smtp, gateways, plugins] = await Promise.all(
        [
            get<IHomeAssistantIntegration>('integration/home-assistant'),
            get<IWebhookRoute>('integration/webhook'),
            get<IMQTTIntegration>('integration/mqtt'),
            get<ISyslogRoute>('connector/syslog'),
            get<ICalendarMonitor>('connector/calendar'),
            get<IRSSMonitor>('connector/rss'),
            get<ISMTPRoute>('connector/smtp'),
            get<IEmailGateway>('connector/email'),
            get<IPlugin>('plugin'),
        ]
    );
    const sources: Source[] = [
        ...ha.map((item) => ({
            ...base('home-assistant', item, item.applicationId),
            ...(item.connectionMode === 'integration' && !item.nativePaired
                ? {state: 'problem' as const, status: 'Waiting for its code'}
                : health(
                      item,
                      item.connectionMode === 'integration' ? 'Paired, both ways' : 'Connected'
                  )),
            lastHeard: item.lastEventAt,
        })),
        ...webhooks.map((item) => ({
            ...base('webhook', item, item.applicationId),
            ...health(item, 'Ready'),
        })),
        ...mqtt.map((item) => ({
            ...base('mqtt', item, item.applicationId),
            ...health(item, 'Connected'),
            lastHeard: item.lastMessageAt,
        })),
        ...syslog.map((item) => ({
            ...base('syslog', item, item.applicationId),
            ...health(item, 'Listening'),
        })),
        ...calendars.map((item) => ({
            ...base('calendar', item, item.applicationId),
            ...health(item, 'Working'),
            lastHeard: item.lastCheckedAt,
        })),
        ...rss.map((item) => ({
            ...base('rss', item, item.applicationId),
            ...health(item, 'Working'),
            lastHeard: item.lastCheckedAt,
        })),
        ...smtp.map((item) => ({
            ...base('email', item, item.applicationId),
            ...health(item, 'Listening'),
        })),
        ...gateways.map((item) => ({
            ...base('email', item, item.sourceApplicationId),
            key: `email-out-${item.id}`,
            ...health(item, 'Sends email'),
            lastHeard: item.lastSentAt,
        })),
        // What a plugin watches can have a problem while the plugin itself works fine.
        ...plugins
            .filter((item) => item.builtIn && item.enabled)
            .map((item) => ({
                ...base('plugin', item, item.applicationId),
                state: 'ok' as const,
                status: item.statusText || 'On',
                page: `/plugins/${item.id}`,
            })),
    ];
    const order = {problem: 0, ok: 1, off: 2};
    return sources.sort((a, b) => order[a.state] - order[b.state] || a.name.localeCompare(b.name));
};

export const loadApiApps = () => get<ApiApp>('admin/service-accounts');

/** Everything that feeds channels. Only administrators may see it. */
export const useSources = (admin: boolean, apps: IApplication[]) => {
    const [sources, setSources] = React.useState<Source[]>();
    const [failed, setFailed] = React.useState(false);
    const appKey = apps.map((app) => app.id + app.name).join();
    React.useEffect(() => {
        if (!admin) return;
        let current = true;
        const load = () =>
            loadSources(apps)
                .then((items) => {
                    if (!current) return;
                    setSources(items);
                    setFailed(false);
                })
                .catch(() => current && setFailed(true));
        void load();
        const timer = window.setInterval(() => void load(), 30000);
        return () => {
            current = false;
            window.clearInterval(timer);
        };
    }, [admin, appKey]);
    return {sources, failed};
};
