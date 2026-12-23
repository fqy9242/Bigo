/** Bigo does not expose the admin template's demo applications or quick links. */
import type { FastEnterConfig } from '@/types/config'

const fastEnterConfig: FastEnterConfig = {
  minWidth: 1200,
  applications: [],
  quickLinks: []
}

export default Object.freeze(fastEnterConfig)
