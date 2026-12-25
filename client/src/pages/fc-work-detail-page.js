import { DetailPage } from '../templates/detail-page.js'
import { api } from '../scripts/api.js'
import { formatDate } from '../scripts/format.js'

class WorkDetailPage extends DetailPage {
    static listPath = '/work'

    fetchItem(slug) {
        return api.works.get(slug)
    }

    formatMeta(work) {
        return formatDate(work.publishedAt)
    }
}

customElements.define('fc-work-detail-page', WorkDetailPage)
