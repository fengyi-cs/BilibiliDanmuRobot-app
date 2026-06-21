import { client } from './client';
import type { BehaviorProfile, BehaviorProfileForm, Envelope } from './types';

export const listBehaviorProfiles = async (): Promise<Envelope<BehaviorProfile[]>> => {
    const response = await client.get<Envelope<BehaviorProfile[]>>('/behavior/profiles');
    return response.data;
};

export const getBehaviorProfile = async (id: number): Promise<Envelope<BehaviorProfile>> => {
    const response = await client.get<Envelope<BehaviorProfile>>(
        `/behavior/profiles/${encodeURIComponent(String(id))}`,
    );
    return response.data;
};

export const createBehaviorProfile = async (
    form: BehaviorProfileForm,
): Promise<Envelope<BehaviorProfile>> => {
    const response = await client.post<Envelope<BehaviorProfile>>('/behavior/profiles', form);
    return response.data;
};

export const updateBehaviorProfile = async (
    id: number,
    form: BehaviorProfileForm,
): Promise<Envelope<BehaviorProfile>> => {
    const response = await client.put<Envelope<BehaviorProfile>>(
        `/behavior/profiles/${encodeURIComponent(String(id))}`,
        form,
    );
    return response.data;
};

export const deleteBehaviorProfile = async (id: number): Promise<Envelope<void>> => {
    const response = await client.delete<Envelope<void>>(
        `/behavior/profiles/${encodeURIComponent(String(id))}`,
    );
    return response.data;
};
