import api from "./client";

// Step-up токен живёт только в памяти страницы: после перезагрузки его нужно
// подтвердить заново. Одноразовый — после использования удаляется.
let stepUpToken: string | null = null;

export interface StepUpRequest {
    username: string;
    password: string;
    totp_code?: string;
}

export async function stepUp(data: StepUpRequest) {
    const { data: response } = await api.post<{ token: string }>(
        "/step-up",
        data,
    );

    stepUpToken = response.token;

    return response;
}

export function takeStepUpToken() {
    const token = stepUpToken;

    stepUpToken = null;

    if (!token) {
        throw new Error("step-up required");
    }

    return token;
}

export function stepUpHeaders() {
    return { "X-Step-Up-Token": takeStepUpToken() };
}

export function resetStepUpToken() {
    stepUpToken = null;
}
