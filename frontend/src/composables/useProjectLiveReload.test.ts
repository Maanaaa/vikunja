import {describe, it, expect, vi, beforeEach, afterEach} from 'vitest'
import {effectScope, ref} from 'vue'

type Callback = (msg: {event?: string, data?: unknown}) => void
const callbacks = new Map<string, Callback>()
const unsubscribe = vi.fn()

vi.mock('@/composables/useWebSocket', () => ({
	useWebSocket: () => ({
		subscribe: (event: string, cb: Callback) => {
			callbacks.set(event, cb)
			return unsubscribe
		},
	}),
}))

import {useProjectLiveReload} from './useProjectLiveReload'

function push(projectId: number) {
	callbacks.get('project.tasks.changed')!({
		event: 'project.tasks.changed',
		data: {project_id: projectId, kind: 'task.updated'},
	})
}

describe('useProjectLiveReload', () => {
	beforeEach(() => {
		vi.useFakeTimers()
		callbacks.clear()
		unsubscribe.mockClear()
	})
	afterEach(() => {
		vi.useRealTimers()
	})

	it('reloads once, debounced, for changes in the shown project', async () => {
		const reload = vi.fn()
		const scope = effectScope()
		scope.run(() => useProjectLiveReload(() => 3, reload))

		push(3)
		push(3)
		expect(reload).not.toHaveBeenCalled()
		await vi.advanceTimersByTimeAsync(700)
		expect(reload).toHaveBeenCalledTimes(1)
		scope.stop()
	})

	it('ignores other projects', async () => {
		const reload = vi.fn()
		const scope = effectScope()
		scope.run(() => useProjectLiveReload(() => 3, reload))

		push(4)
		await vi.advanceTimersByTimeAsync(2000)
		expect(reload).not.toHaveBeenCalled()
		scope.stop()
	})

	it('reloads saved filters on any project change', async () => {
		const reload = vi.fn()
		const scope = effectScope()
		scope.run(() => useProjectLiveReload(() => -2, reload))

		push(4)
		await vi.advanceTimersByTimeAsync(700)
		expect(reload).toHaveBeenCalledTimes(1)
		scope.stop()
	})

	it('waits while busy', async () => {
		const reload = vi.fn()
		const busy = ref(true)
		const scope = effectScope()
		scope.run(() => useProjectLiveReload(() => 3, reload, () => busy.value))

		push(3)
		await vi.advanceTimersByTimeAsync(3000)
		expect(reload).not.toHaveBeenCalled()
		busy.value = false
		await vi.advanceTimersByTimeAsync(1600)
		expect(reload).toHaveBeenCalledTimes(1)
		scope.stop()
	})

	it('unsubscribes when the view goes away', () => {
		const scope = effectScope()
		scope.run(() => useProjectLiveReload(() => 3, vi.fn()))
		scope.stop()
		expect(unsubscribe).toHaveBeenCalledTimes(1)
	})
})
