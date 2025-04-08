import axios from 'axios';
import type { ScanPass, PotentialMatchDetails } from '../types';

// Hardcode the API URL to use localhost
const API_BASE_URL = 'http://localhost:8081/api';

const api = axios.create({
    baseURL: API_BASE_URL,
    headers: {
        'Content-Type': 'application/json'
    }
});

// Add request interceptor for logging
api.interceptors.request.use(request => {
    console.log('Starting Request:', request.method?.toUpperCase(), request.url);
    if (request.baseURL && request.url) {
        console.log('Full URL:', request.baseURL + request.url);
    }
    return request;
});

// Add response interceptor for logging
api.interceptors.response.use(
    response => {
        console.log('Response:', response.status, response.config.url);
        if (response.config.url?.includes('/scan-passes/')) {
            console.log('Scan pass response data:', response.data);
        }
        return response;
    },
    error => {
        console.error('API Error:', error.message);
        if (error.response) {
            console.error('Response data:', error.response.data);
            console.error('Response status:', error.response.status);
            console.error('Response headers:', error.response.headers);
        }
        return Promise.reject(error);
    }
);

function pascalToCamel(obj: any): any {
    if (Array.isArray(obj)) {
        return obj.map(pascalToCamel);
    }
    if (obj !== null && typeof obj === 'object') {
        return Object.keys(obj).reduce((result, key) => {
            // Convert PascalCase to snake_case
            const snakeKey = key.replace(/([A-Z])/g, '_$1').toLowerCase().replace(/^_/, '');
            result[snakeKey] = pascalToCamel(obj[key]);
            return result;
        }, {} as any);
    }
    return obj;
}

export async function getScanPasses(): Promise<ScanPass[]> {
    console.log('Fetching scan passes...');
    const response = await api.get<any[]>('/scan-passes');
    console.log('Scan passes response:', response.data);
    return pascalToCamel(response.data) as ScanPass[];
}

export async function getScanPassDetails(id: number): Promise<ScanPass> {
    const response = await api.get(`/scan-passes/${id}`);
    return pascalToCamel(response.data) as ScanPass;
}

export async function getPotentialMatches(scan_id: number): Promise<PotentialMatchDetails[]> {
    const response = await api.get(`/scan-passes/${scan_id}/matches`);
    return pascalToCamel(response.data) as PotentialMatchDetails[];
}

export async function ignorePotentialMatch(match_id: number): Promise<void> {
    await api.post(`/potential-matches/${match_id}/ignore`);
}

export async function archivePotentialMatch(match_id: number): Promise<void> {
    await api.post(`/potential-matches/${match_id}/archive`);
}

export async function deleteScanPass(id: number): Promise<void> {
    await api.delete(`/scan-passes/${id}`);
} 