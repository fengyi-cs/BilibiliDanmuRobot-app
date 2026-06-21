import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
    createBehaviorProfile,
    deleteBehaviorProfile,
    getBehaviorProfile,
    listBehaviorProfiles,
    updateBehaviorProfile,
} from './behaviorProfiles';
import { client } from './client';
import type { BehaviorProfileForm } from './types';

vi.mock('./client', () => ({
    client: {
        get: vi.fn(),
        post: vi.fn(),
        put: vi.fn(),
        delete: vi.fn(),
    },
}));

const mockedClient = client as unknown as {
    get: ReturnType<typeof vi.fn>;
    post: ReturnType<typeof vi.fn>;
    put: ReturnType<typeof vi.fn>;
    delete: ReturnType<typeof vi.fn>;
};

const makeForm = (): BehaviorProfileForm =>
    ({
        name: 'Friendly Host',
        danmuLen: 30,
        entryMsg: 'welcome',
        goodbyeInfo: 'bye',
        pkNotice: false,
        showBlockMsg: false,
        keywordReply: true,
        keywordReplyList: { hi: 'hello' },
        talkRobotCmd: '#chat',
        fuzzyMatchCmd: false,
        robotName: 'bot',
        interactWord: true,
        welcomeUseAt: false,
        welcomeDanmu: ['welcome {user}'],
        interactWordByTime: false,
        welcomeDanmuByTime: [],
        entryEffect: false,
        welcomeHighWealthy: false,
        welcomeHighWealthyLevel: 0,
        thanksFocus: false,
        thanksShare: false,
        interactSelf: false,
        interactAnchor: false,
        focusDanmu: [],
        welcomeSwitch: false,
        welcomeString: {},
        welcomeBlacklist: [],
        welcomeBlacklistWide: [],
        thanksGift: false,
        thanksGiftUseAt: false,
        thanksGiftTimeout: 0,
        thanksBlindBoxTimeout: 0,
        thanksMinCost: 0,
        blindBoxProfitLossStat: false,
        thanksGiftTemplate: '',
        thanksGiftAtTemplate: '',
        thanksGiftBossTemplate: '',
        cronDanmu: false,
        cronDanmuList: [],
        drawByLot: false,
        drawLotsList: [],
        signInEnable: false,
        danmuCntEnable: false,
        blindBoxStat: false,
    }) as BehaviorProfileForm;

beforeEach(() => {
    vi.clearAllMocks();
});

afterEach(() => {
    vi.resetAllMocks();
});

describe('behaviorProfiles api client', () => {
    it('listBehaviorProfiles GETs /behavior/profiles and returns the envelope', async () => {
        const envelope = { code: true, data: [{ id: 1, name: 'A' }] };
        mockedClient.get.mockResolvedValueOnce({ data: envelope });

        const result = await listBehaviorProfiles();

        expect(mockedClient.get).toHaveBeenCalledWith('/behavior/profiles');
        expect(result).toBe(envelope);
    });

    it('getBehaviorProfile GETs the id-scoped path', async () => {
        const envelope = { code: true, data: { id: 7, name: 'B' } };
        mockedClient.get.mockResolvedValueOnce({ data: envelope });

        const result = await getBehaviorProfile(7);

        expect(mockedClient.get).toHaveBeenCalledWith('/behavior/profiles/7');
        expect(result).toBe(envelope);
    });

    it('createBehaviorProfile POSTs the form body', async () => {
        const form = makeForm();
        const envelope = { code: true, data: { id: 3, ...form } };
        mockedClient.post.mockResolvedValueOnce({ data: envelope });

        const result = await createBehaviorProfile(form);

        expect(mockedClient.post).toHaveBeenCalledWith('/behavior/profiles', form);
        expect(result).toBe(envelope);
    });

    it('updateBehaviorProfile PUTs the id-scoped path with the form body', async () => {
        const form = makeForm();
        const envelope = { code: true, data: { id: 9, ...form } };
        mockedClient.put.mockResolvedValueOnce({ data: envelope });

        const result = await updateBehaviorProfile(9, form);

        expect(mockedClient.put).toHaveBeenCalledWith('/behavior/profiles/9', form);
        expect(result).toBe(envelope);
    });

    it('deleteBehaviorProfile DELETEs the id-scoped path', async () => {
        const envelope = { code: true };
        mockedClient.delete.mockResolvedValueOnce({ data: envelope });

        const result = await deleteBehaviorProfile(5);

        expect(mockedClient.delete).toHaveBeenCalledWith('/behavior/profiles/5');
        expect(result).toBe(envelope);
    });
});
