import { AxiosError } from 'axios';
import { describe, expect, it } from 'vitest';

import { getAPIErrorMessage } from './client';

describe('getAPIErrorMessage', () => {
    it('uses the control-plane envelope message for a 502', () => {
        const error = new AxiosError('Request failed with status code 502', 'ERR_BAD_RESPONSE', undefined, undefined, {
            data: { code: false, msg: 'chat test failed: upstream HTTP 503: no available providers' },
            status: 502,
            statusText: 'Bad Gateway',
            headers: {},
            config: { headers: {} } as never,
        });

        expect(getAPIErrorMessage(error)).toBe('chat test failed: upstream HTTP 503: no available providers');
    });

    it('falls back to an HTTP status when a reverse proxy returns no envelope', () => {
        const error = new AxiosError('Request failed with status code 502', 'ERR_BAD_RESPONSE', undefined, undefined, {
            data: '<html>bad gateway</html>',
            status: 502,
            statusText: 'Bad Gateway',
            headers: {},
            config: { headers: {} } as never,
        });

        expect(getAPIErrorMessage(error)).toBe('HTTP 502: Bad Gateway');
    });
});
