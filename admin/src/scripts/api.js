export class UnauthorizedError extends Error {}

async function request(method, path, body) {
    const options = { method, headers: { Accept: 'application/json' } }

    if (body instanceof FormData) {
        options.body = body
    } else if (body !== undefined) {
        options.headers['Content-Type'] = 'application/json'
        options.body = JSON.stringify(body)
    }

    const response = await fetch(path, options)

    if (response.status === 401 && path !== '/api/login') throw new UnauthorizedError()
    if (response.status === 204) return null

    const data = await response.json().catch(() => null)

    if (!response.ok) throw new Error(data?.error ?? `Request failed with status ${response.status}`)

    return data
}

export const api = {
    login: (password) => request('POST', '/api/login', { password }),
    logout: () => request('POST', '/api/logout'),
    session: () => request('GET', '/api/session'),
    works: {
        list: () => request('GET', '/api/works'),
        get: (id) => request('GET', `/api/works/${id}`),
        create: (work) => request('POST', '/api/works', work),
        update: (id, work) => request('PUT', `/api/works/${id}`, work),
        remove: (id) => request('DELETE', `/api/works/${id}`),
        uploadCover: (id, file) => {
            const form = new FormData()
            form.append('file', file)
            return request('POST', `/api/works/${id}/cover`, form)
        },
        removeCover: (id) => request('DELETE', `/api/works/${id}/cover`)
    }
}
