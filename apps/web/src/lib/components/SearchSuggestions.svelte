<!--
	Suggestions under the search box while it has focus: the JAV code the
	text names, earlier searches, then performers, studios and tags of the
	library by name; with nothing typed, the recent searches. Arrow keys move
	the highlight, Enter searches the highlighted one, Escape closes. The
	parent places it (it fills its positioned parent's width) and passes the
	box's keydown events on through handleKey.
-->
<script lang="ts">
	import BarcodeIcon from 'phosphor-svelte/lib/BarcodeIcon';
	import BuildingsIcon from 'phosphor-svelte/lib/BuildingsIcon';
	import ClockCounterClockwiseIcon from 'phosphor-svelte/lib/ClockCounterClockwiseIcon';
	import TagIcon from 'phosphor-svelte/lib/TagIcon';
	import UserIcon from 'phosphor-svelte/lib/UserIcon';
	import { fetchSearchSuggestions, type SearchSuggestionRow } from '$lib/search';

	// How long typing must pause before suggestions are asked for.
	const DEBOUNCE_MS = 150;

	/** What each kind is called beside its suggestion. */
	const KIND_LABELS: Record<SearchSuggestionRow['kind'], string> = {
		CODE: 'JAV code',
		RECENT: 'Recent',
		PERFORMER: 'Performer',
		STUDIO: 'Studio',
		TAG: 'Tag'
	};

	interface Props {
		query: string;
		open: boolean;
		onpick: (text: string) => void;
	}

	let { query, open = $bindable(), onpick }: Props = $props();

	let suggestions = $state<SearchSuggestionRow[]>([]);
	let highlighted = $state(-1);
	// Counts requests, so a slow answer to earlier text doesn't replace a newer one.
	let requestNumber = 0;

	$effect(() => {
		const text = query;
		if (!open) return;
		const timer = setTimeout(() => void load(text), DEBOUNCE_MS);
		return () => clearTimeout(timer);
	});

	/** Asks for the suggestions of text and shows them unless newer text was typed. */
	async function load(text: string) {
		requestNumber++;
		const asked = requestNumber;
		const found = await fetchSearchSuggestions(text.trim());
		if (asked !== requestNumber) return;
		suggestions = found;
		highlighted = -1;
	}

	/**
	 * Handles a key pressed in the search box; returns true when it picked a
	 * suggestion, so the box doesn't also submit.
	 */
	export function handleKey(event: KeyboardEvent): boolean {
		if (!open || suggestions.length === 0) return false;
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			highlighted = (highlighted + 1) % suggestions.length;
			return false;
		}
		if (event.key === 'ArrowUp') {
			event.preventDefault();
			highlighted--;
			if (highlighted < 0) highlighted = suggestions.length - 1;
			return false;
		}
		if (event.key === 'Escape') {
			open = false;
			return false;
		}
		if (event.key === 'Enter' && highlighted >= 0) {
			event.preventDefault();
			pick(suggestions[highlighted]);
			return true;
		}
		return false;
	}

	/** Searches a suggestion and closes the list. */
	function pick(suggestion: SearchSuggestionRow) {
		open = false;
		onpick(suggestion.text);
	}
</script>

{#if open && suggestions.length > 0}
	<div class="menu-panel absolute inset-x-0 top-full z-40 mt-2 flex flex-col p-1.5" role="listbox">
		{#each suggestions as suggestion, index (suggestion.kind + suggestion.text)}
			<button
				type="button"
				role="option"
				aria-selected={index === highlighted}
				class="menu-item"
				class:menu-item-highlighted={index === highlighted}
				onmousedown={(event) => event.preventDefault()}
				onclick={() => pick(suggestion)}
			>
				<span class="text-base-content/50 shrink-0">
					{#if suggestion.kind === 'CODE'}
						<BarcodeIcon size={16} />
					{:else if suggestion.kind === 'RECENT'}
						<ClockCounterClockwiseIcon size={16} />
					{:else if suggestion.kind === 'PERFORMER'}
						<UserIcon size={16} />
					{:else if suggestion.kind === 'STUDIO'}
						<BuildingsIcon size={16} />
					{:else}
						<TagIcon size={16} />
					{/if}
				</span>
				<span class="min-w-0 flex-1 truncate">{suggestion.text}</span>
				<span class="text-base-content/40 shrink-0 text-xs">{KIND_LABELS[suggestion.kind]}</span>
			</button>
		{/each}
	</div>
{/if}
