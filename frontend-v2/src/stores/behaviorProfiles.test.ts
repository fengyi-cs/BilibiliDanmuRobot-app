import { setActivePinia, createPinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
    createBehaviorProfile,
    deleteBehaviorProfile,
    listBehaviorProfiles,
    updateBehaviorProfile,
} from '../api/behaviorProfiles';
import type { BehaviorProfile, BehaviorProfileForm } from '../api/types';
import { useBehaviorProfilesStore } from './behaviorProfiles';

vi.mock('../api/behaviorProfiles', () => ({
    listBehaviorProfiles: vi.fn(),
    createBehaviorProfile: vi.fn(),
    updateBehaviorProfile: vi.fn(),
    deleteBehaviorProfile: vi.fn(),
}));

const mockedList = vi.mocked(listBehaviorProfiles);
const mockedCreate = vi.mocked(createBehaviorProfile);
const mockedUpdate = vi.mocked(updateBehaviorProfile);
const mockedDelete = vi.mocked(deleteBehaviorProfile);

const profile = (id: number, name: string): BehaviorProfile =>
    ({ id, name, createdAt: 0, updatedAt: 0 }) as BehaviorProfile;

const form = (name: string): BehaviorProfileForm => ({ name }) as BehaviorProfileForm;

beforeEach(() => {
    setActivePinia(createPinia());
    vi.clearAllMocks();
});

describe('useBehaviorProfilesStore', () => {
    it('fetch populates items and clears loading', async () => {
        mockedList.mockResolvedValueOnce({ code: true, data: [profile(1, 'A')] });

        const store = useBehaviorProfilesStore();
        await store.fetch();

        expect(mockedList).toHaveBeenCalledOnce();
        expect(store.items).toEqual([profile(1, 'A')]);
        expect(store.loading).toBe(false);
    });

    it('fetch defaults items to [] when data is missing', async () => {
        mockedList.mockResolvedValueOnce({ code: true });

        const store = useBehaviorProfilesStore();
        await store.fetch();

        expect(store.items).toEqual([]);
    });

    it('fetch throws and resets loading when envelope code is false', async () => {
        mockedList.mockResolvedValueOnce({ code: false, msg: 'boom' });

        const store = useBehaviorProfilesStore();
        await expect(store.fetch()).rejects.toThrow('boom');
        expect(store.loading).toBe(false);
    });

    it('create calls api then refreshes the list', async () => {
        mockedCreate.mockResolvedValueOnce({ code: true, data: profile(2, 'B') });
        mockedList.mockResolvedValueOnce({ code: true, data: [profile(2, 'B')] });

        const store = useBehaviorProfilesStore();
        await store.create(form('B'));

        expect(mockedCreate).toHaveBeenCalledWith(form('B'));
        expect(mockedList).toHaveBeenCalledOnce();
        expect(store.items).toEqual([profile(2, 'B')]);
    });

    it('create throws on failure and does not refresh', async () => {
        mockedCreate.mockResolvedValueOnce({ code: false, msg: 'nope' });

        const store = useBehaviorProfilesStore();
        await expect(store.create(form('B'))).rejects.toThrow('nope');
        expect(mockedList).not.toHaveBeenCalled();
        expect(store.loading).toBe(false);
    });

    it('update calls api with id+form then refreshes', async () => {
        mockedUpdate.mockResolvedValueOnce({ code: true, data: profile(3, 'C2') });
        mockedList.mockResolvedValueOnce({ code: true, data: [profile(3, 'C2')] });

        const store = useBehaviorProfilesStore();
        await store.update(3, form('C2'));

        expect(mockedUpdate).toHaveBeenCalledWith(3, form('C2'));
        expect(store.items).toEqual([profile(3, 'C2')]);
    });

    it('remove calls api then refreshes', async () => {
        mockedDelete.mockResolvedValueOnce({ code: true });
        mockedList.mockResolvedValueOnce({ code: true, data: [] });

        const store = useBehaviorProfilesStore();
        await store.remove(4);

        expect(mockedDelete).toHaveBeenCalledWith(4);
        expect(store.items).toEqual([]);
    });

    it('remove throws on failure (e.g. 409 referenced) and does not refresh', async () => {
        mockedDelete.mockResolvedValueOnce({ code: false, msg: 'profile is referenced by instance(s)' });

        const store = useBehaviorProfilesStore();
        await expect(store.remove(4)).rejects.toThrow('referenced');
        expect(mockedList).not.toHaveBeenCalled();
        expect(store.loading).toBe(false);
    });
});
