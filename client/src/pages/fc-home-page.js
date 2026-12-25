import '../components/post-list/fc-post-list.js'
import { baseStyles, pageStyles } from '../styles/base.js'
import { api } from '../scripts/api.js'

const LATEST_POSTS_LIMIT = 3

const sheet = new CSSStyleSheet()

sheet.replaceSync(`
    .page {
        display: flex;
        flex-direction: column;
        gap: 2rem;
    }

    .intro {
        display: flex;
        flex-direction: column;
        gap: 1rem;
        line-height: 1.7;
        max-width: 40rem;
    }

    .intro a {
        color: var(--color-text-secondary);
    }

    .latest h2 {
        font-size: var(--text-h4);
    }

    /* Aligned with the section headings, unlike the centered message of the listings */
    .section .message {
        align-items: flex-start;
        text-align: left;
    }
`)

class HomePage extends HTMLElement {
    constructor() {
        super()

        const shadow = this.attachShadow({ mode: 'open' })

        shadow.adoptedStyleSheets = [baseStyles, pageStyles, sheet]
        shadow.innerHTML = `
            <main class="page">
                <section class="section">
                    <h1>Welcome</h1>
                    <div class="intro content" hidden></div>
                    <div class="message intro-message" role="status" hidden><p class="text"></p></div>
                </section>
                <section class="section latest" hidden>
                    <h2>Latest blog posts</h2>
                    <fc-post-list></fc-post-list>
                    <div class="message latest-message" role="status" hidden><p class="text">Failed to load content</p></div>
                </section>
            </main>
        `

        this._intro = shadow.querySelector('.intro')
        this._introMessage = shadow.querySelector('.intro-message')
        this._introMessageText = this._introMessage.querySelector('.text')
        this._latest = shadow.querySelector('.latest')
        this._latestMessage = shadow.querySelector('.latest-message')
        this._postList = shadow.querySelector('fc-post-list')
    }

    connectedCallback() {
        this._loadWelcome()
        this._loadLatestPosts()
    }

    async _loadWelcome() {
        try {
            const content = await api.content.get('welcome')

            if (!content?.value) {
                this._showIntroMessage('No content yet')
                return
            }

            // Text written by the author (future admin panel), treated as trusted HTML
            this._intro.innerHTML = content.value
            this._intro.hidden = false
        } catch (error) {
            console.error(error)
            this._showIntroMessage('Failed to load content')
        }
    }

    _showIntroMessage(message) {
        this._introMessageText.textContent = message
        this._introMessage.hidden = false
    }

    async _loadLatestPosts() {
        try {
            const posts = await api.posts.list()
            const latest = posts.slice(0, LATEST_POSTS_LIMIT)

            if (latest.length === 0) return

            this._postList.posts = latest
            this._latest.hidden = false
        } catch (error) {
            // An empty list isn't an error: the section stays hidden. A failure shows it with the message
            console.error(error)
            this._postList.hidden = true
            this._latestMessage.hidden = false
            this._latest.hidden = false
        }
    }
}

customElements.define('fc-home-page', HomePage)
