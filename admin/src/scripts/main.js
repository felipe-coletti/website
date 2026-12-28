import { api, UnauthorizedError } from './api.js'

const view = document.getElementById('view')
const logoutButton = document.getElementById('logout')

// Hash routes: #/works, #/works/new, #/works/:id
const routes = [
    { pattern: /^#\/works\/new$/, render: () => renderWorkForm(null) },
    { pattern: /^#\/works\/(\d+)$/, render: (id) => renderWorkForm(id) },
    { pattern: /^#\/works$/, render: () => renderWorks() }
]

// Template that escapes interpolated values; fragments built by html`` (and lists of them) go in unescaped
class SafeHtml {
    constructor(value) { this.value = value }
    toString() { return this.value }
}

function html(strings, ...values) {
    const render = (value) => {
        if (value instanceof SafeHtml) return value.value
        if (Array.isArray(value)) return value.map(render).join('')
        return escapeHtml(value ?? '')
    }

    return new SafeHtml(strings.reduce((out, str, i) => out + str + (i < values.length ? render(values[i]) : ''), ''))
}

function escapeHtml(value = '') {
    return String(value)
        .replaceAll('&', '&amp;')
        .replaceAll('<', '&lt;')
        .replaceAll('>', '&gt;')
        .replaceAll('"', '&quot;')
        .replaceAll("'", '&#39;')
}

function status(work) {
    if (!work.isPublished) return 'Draft'
    if (work.publishedAt && new Date(work.publishedAt) > new Date()) return 'Scheduled'
    return 'Published'
}

function formatDate(iso) {
    return iso ? new Date(iso).toLocaleString() : ''
}

// <input type="datetime-local"> works in local time, without a time zone: "2026-11-07T14:30"
function toLocalInput(iso) {
    if (!iso) return ''
    const date = new Date(iso)
    return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16)
}

function fromLocalInput(value) {
    return value ? new Date(value).toISOString() : null
}

async function render() {
    const hash = window.location.hash || '#/works'

    for (const { pattern, render } of routes) {
        const match = hash.match(pattern)

        if (match) {
            try {
                await render(...match.slice(1))
            } catch (error) {
                handleError(error)
            }
            return
        }
    }

    window.location.hash = '#/works'
}

function handleError(error) {
    if (error instanceof UnauthorizedError) {
        renderLogin()
        return
    }

    console.error(error)
    view.innerHTML = html`<p class="error">${error.message}</p>`
}

function renderLogin() {
    logoutButton.hidden = true
    view.innerHTML = `
        <form class="card login" id="login">
            <h1>Log in</h1>
            <label>Password <input type="password" name="password" autocomplete="current-password" autofocus required></label>
            <p class="error" hidden></p>
            <button type="submit">Log in</button>
        </form>
    `

    const form = document.getElementById('login')

    form.addEventListener('submit', async (event) => {
        event.preventDefault()

        try {
            await api.login(form.password.value)
            render()
        } catch (error) {
            showError(form, error)
        }
    })
}

async function renderWorks() {
    const works = await api.works.list()

    logoutButton.hidden = false
    view.innerHTML = html`
        <div class="heading">
            <h1>Works</h1>
            <a class="button" href="#/works/new">New work</a>
        </div>
        ${works.length === 0 ? html`<p class="muted">No works yet.</p>` : html`
        <table>
            <thead><tr><th>Title</th><th>Status</th><th>Publication</th><th>Cover</th></tr></thead>
            <tbody>
                ${works.map(work => html`
                    <tr>
                        <td><a href="#/works/${work.id}">${work.title}</a></td>
                        <td><span class="status status-${status(work).toLowerCase()}">${status(work)}</span></td>
                        <td>${formatDate(work.publishedAt)}</td>
                        <td>${work.cover ? 'Yes' : ''}</td>
                    </tr>
                `)}
            </tbody>
        </table>`}
    `
}

async function renderWorkForm(id) {
    const work = id ? await api.works.get(id) : { title: '', content: '', isPublished: false, publishedAt: null }

    logoutButton.hidden = false
    view.innerHTML = html`
        <a href="#/works" class="back">← Works</a>
        <h1>${id ? work.title : 'New work'}</h1>
        ${id ? html`<p class="muted">URL: /work/${work.slug} · ${status(work)}</p>` : ''}

        <form class="card" id="work">
            <label>Title <input type="text" name="title" value="${work.title}" required></label>
            <label>Content (HTML) <textarea name="content" rows="14">${work.content ?? ''}</textarea></label>
            <label class="inline"><input type="checkbox" name="isPublished" ${work.isPublished ? html`checked` : ''}> Published</label>
            <label>Publication date <input type="datetime-local" name="publishedAt" value="${toLocalInput(work.publishedAt)}"></label>
            <p class="muted">Published without a date goes live now. A future date schedules the publication.</p>
            <p class="error" hidden></p>
            <div class="actions">
                <button type="submit">${id ? 'Save' : 'Create'}</button>
                ${id ? html`<button type="button" class="danger" id="delete">Delete</button>` : ''}
            </div>
        </form>

        ${id ? html`
        <section class="card" id="cover">
            <h2>Cover</h2>
            ${work.cover ? html`<img class="preview" src="${work.cover.src}" alt="">` : html`<p class="muted">No cover.</p>`}
            <label>Upload image (JPEG, PNG or GIF, up to 20 MB) <input type="file" name="file" accept="image/jpeg,image/png,image/gif"></label>
            <p class="error" hidden></p>
            <div class="actions">
                <button type="button" id="upload">Upload</button>
                ${work.cover ? html`<button type="button" class="danger" id="remove-cover">Remove cover</button>` : ''}
            </div>
        </section>` : ''}
    `

    const form = document.getElementById('work')

    form.addEventListener('submit', async (event) => {
        event.preventDefault()

        const input = {
            title: form.title.value,
            content: form.content.value,
            isPublished: form.isPublished.checked,
            publishedAt: fromLocalInput(form.publishedAt.value)
        }

        try {
            const saved = id ? await api.works.update(id, input) : await api.works.create(input)

            if (id) render()
            else window.location.hash = `#/works/${saved.id}`
        } catch (error) {
            showError(form, error)
        }
    })

    if (!id) return

    document.getElementById('delete').addEventListener('click', async () => {
        if (!confirm(`Delete "${work.title}"? This cannot be undone.`)) return

        try {
            await api.works.remove(id)
            window.location.hash = '#/works'
        } catch (error) {
            showError(form, error)
        }
    })

    const cover = document.getElementById('cover')

    document.getElementById('upload').addEventListener('click', async (event) => {
        const file = cover.querySelector('input[type=file]').files[0]
        if (!file) return

        event.target.disabled = true
        event.target.textContent = 'Uploading...'

        try {
            await api.works.uploadCover(id, file)
            render()
        } catch (error) {
            showError(cover, error)
            event.target.disabled = false
            event.target.textContent = 'Upload'
        }
    })

    document.getElementById('remove-cover')?.addEventListener('click', async () => {
        try {
            await api.works.removeCover(id)
            render()
        } catch (error) {
            showError(cover, error)
        }
    })
}

function showError(container, error) {
    if (error instanceof UnauthorizedError) {
        renderLogin()
        return
    }

    const message = container.querySelector('.error')
    message.textContent = error.message
    message.hidden = false
}

logoutButton.addEventListener('click', async () => {
    await api.logout()
    renderLogin()
})

window.addEventListener('hashchange', render)
render()
