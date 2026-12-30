import React from 'react';

interface InstallPromptEvent extends Event {
    prompt: () => Promise<void>;
    userChoice: Promise<{outcome: 'accepted' | 'dismissed'; platform: string}>;
}

// The browser offers this once per page load, often before anyone signs in, so
// it is kept here rather than in a component that may not be on screen yet.
let offered: InstallPromptEvent | null = null;
const listeners = new Set<VoidFunction>();
const set = (value: InstallPromptEvent | null) => {
    offered = value;
    listeners.forEach((listener) => listener());
};
window.addEventListener('beforeinstallprompt', (event) => {
    event.preventDefault();
    set(event as InstallPromptEvent);
});
window.addEventListener('appinstalled', () => set(null));

/** Installs Monita as an app, or undefined when the browser doesn't offer it. */
export const useInstallPrompt = () => {
    const prompt = React.useSyncExternalStore(
        (listener) => {
            listeners.add(listener);
            return () => listeners.delete(listener);
        },
        () => offered
    );
    if (!prompt) return undefined;
    return async () => {
        await prompt.prompt();
        await prompt.userChoice;
        set(null);
    };
};
