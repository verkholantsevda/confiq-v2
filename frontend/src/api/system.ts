import api from "./client";

export interface SystemStatus {
    uptime_seconds: number;
    database_size_bytes: number;
    app_version: string;
}

export async function getSystemStatus() {
    const { data } = await api.get<SystemStatus>("/system/status");
    return data;
}
