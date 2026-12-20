import {onScopeDispose, toValue, type MaybeRefOrGetter} from 'vue'

import {useWebSocket} from '@/composables/useWebSocket'

interface ProjectTasksChanged {
	project_id: number
	task_id?: number
	doer_id?: number
	kind: string
}

const DEBOUNCE_MS = 600
const BUSY_RETRY_MS = 1500

/**
 * Reloads a project view when someone changes its tasks, through the
 * `project.tasks.changed` WebSocket event. The reload is debounced, waits
 * while `isBusy` is true (drag in progress, request in flight) and runs when
 * the tab becomes visible again if it was hidden.
 */
export function useProjectLiveReload(
	projectId: MaybeRefOrGetter<number | undefined>,
	reload: () => unknown,
	isBusy: () => boolean = () => false,
) {
	const {subscribe} = useWebSocket()

	let timer: ReturnType<typeof setTimeout> | null = null
	let pendingWhileHidden = false

	function schedule(delay = DEBOUNCE_MS) {
		if (timer) clearTimeout(timer)
		timer = setTimeout(run, delay)
	}

	async function run() {
		timer = null
		if (document.hidden) {
			pendingWhileHidden = true
			return
		}
		if (isBusy()) {
			schedule(BUSY_RETRY_MS)
			return
		}
		try {
			await reload()
		} catch (e) {
			console.warn('Live reload failed', e)
		}
	}

	function onVisibilityChange() {
		if (!document.hidden && pendingWhileHidden) {
			pendingWhileHidden = false
			schedule(0)
		}
	}

	const unsubscribe = subscribe('project.tasks.changed', (msg) => {
		const data = msg.data as ProjectTasksChanged | undefined
		const current = Number(toValue(projectId))
		if (!data || !current) return
		// Saved filters (negative ids) can show tasks from any project the
		// user can read, and the server only sends events for those.
		if (current > 0 && data.project_id !== current) return
		schedule()
	})

	document.addEventListener('visibilitychange', onVisibilityChange)

	onScopeDispose(() => {
		unsubscribe()
		document.removeEventListener('visibilitychange', onVisibilityChange)
		if (timer) clearTimeout(timer)
	})
}
