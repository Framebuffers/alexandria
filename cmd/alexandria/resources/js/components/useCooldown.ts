import { useEffect, useState } from 'react';

/** Counts down the seconds the server asked for. The server enforces the wait; this only shows it. */
export function useCooldown() {
    const [seconds, setSeconds] = useState(0);

    useEffect(() => {
        if (seconds <= 0) {
            return;
        }
        const timer = setTimeout(() => setSeconds(seconds - 1), 1000);

        return () => clearTimeout(timer);
    }, [seconds]);

    return [seconds, setSeconds] as const;
}
