import { client } from './client';
import type {
    AIChatReq,
    AIChatResult,
    AIHealthReq,
    AIHealthResult,
    AIModelsResult,
    AITemplate,
    AITemplateForm,
    Envelope,
} from './types';

// The test probe endpoints can take a while (backend uses an extended write
// deadline up to 40s). Override the default 10s client timeout for those calls.
const TEST_TIMEOUT_MS = 45000;

export const listAITemplates = async (): Promise<Envelope<AITemplate[]>> => {
    const response = await client.get<Envelope<AITemplate[]>>('/ai/templates');
    return response.data;
};

export const getAITemplate = async (id: number): Promise<Envelope<AITemplate>> => {
    const response = await client.get<Envelope<AITemplate>>(`/ai/templates/${encodeURIComponent(String(id))}`);
    return response.data;
};

export const createAITemplate = async (form: AITemplateForm): Promise<Envelope<AITemplate>> => {
    const response = await client.post<Envelope<AITemplate>>('/ai/templates', form);
    return response.data;
};

export const updateAITemplate = async (id: number, form: AITemplateForm): Promise<Envelope<AITemplate>> => {
    const response = await client.put<Envelope<AITemplate>>(`/ai/templates/${encodeURIComponent(String(id))}`, form);
    return response.data;
};

export const deleteAITemplate = async (id: number): Promise<Envelope<void>> => {
    const response = await client.delete<Envelope<void>>(`/ai/templates/${encodeURIComponent(String(id))}`);
    return response.data;
};

export const testAIHealth = async (req: AIHealthReq): Promise<Envelope<AIHealthResult>> => {
    const response = await client.post<Envelope<AIHealthResult>>('/ai/test/health', req, {
        timeout: TEST_TIMEOUT_MS,
    });
    return response.data;
};

export const listAIModels = async (req: AIHealthReq): Promise<Envelope<AIModelsResult>> => {
    const response = await client.post<Envelope<AIModelsResult>>('/ai/models', req, {
        timeout: 15000,
    });
    return response.data;
};

export const testAIChat = async (req: AIChatReq): Promise<Envelope<AIChatResult>> => {
    const response = await client.post<Envelope<AIChatResult>>('/ai/test/chat', req, {
        timeout: TEST_TIMEOUT_MS,
    });
    return response.data;
};
