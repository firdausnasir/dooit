// The browser's side of a passkey. The server asks a question, the device signs the answer
// after a face, a finger or its code, and the page sends that answer like any other change.

/** Browsers allow passkeys on https and localhost only. An older one cannot read the question. */
export const canPasskey = isSecureContext && typeof window.PublicKeyCredential?.parseRequestOptionsFromJSON === 'function';

/** Text for the owner, next to the field that it is about. field is empty when there is none. */
export class PasskeyProblem extends Error {
    constructor(
        message: string,
        readonly field = '',
    ) {
        super(message);
    }
}

async function ask<T>(url: string, data: Record<string, unknown> = {}): Promise<T> {
    const res = await fetch(url, {
        method: 'POST',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
    }).catch(() => null);
    if (!res) throw new PasskeyProblem('Dooit is not answering.');
    const said = await res.json().catch(() => null);
    if (res.ok && said) return said as T;
    const [first] = Object.entries((said?.errors ?? {}) as Record<string, string[]>);
    throw first ? new PasskeyProblem(String([first[1]].flat()[0]), first[0]) : new PasskeyProblem('Something went wrong. Load the page again.');
}

/** null: he closed the window of the device, which needs no words. */
async function answer(asked: Promise<Credential | null>) {
    try {
        const made = await asked;
        return made && JSON.stringify(made);
    } catch (e) {
        const { name } = e as DOMException;
        if (name === 'NotAllowedError' || name === 'AbortError') return null;
        throw new PasskeyProblem(name === 'InvalidStateError' ? 'This device has a passkey already.' : 'This device cannot use a passkey here.');
    }
}

export async function newPasskey(password: string) {
    const question = await ask<PublicKeyCredentialCreationOptionsJSON>('/settings/passkeys/question', { password });
    return answer(navigator.credentials.create({ publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(question) }));
}

export async function usePasskey() {
    const question = await ask<PublicKeyCredentialRequestOptionsJSON>('/login/passkey/question');
    return answer(navigator.credentials.get({ publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(question) }));
}
