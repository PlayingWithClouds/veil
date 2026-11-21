// Where search results go as the sites answer, so the screen never
// reshuffles: results are only ever appended. Each result arrives with the
// backend's score (how well it answers the query, fits the user's taste,
// where its site placed it, how good a watch it is), comparable across
// sites. Results wait until released, then go on screen best first: the
// first release fills the top places with the best of what the fast sites
// answered, later ones append what came in since, again best first.

/** How many places the top of the results has. */
export const TOP_PLACES = 20;

/** Something with an id: a result. */
export interface Identified {
	id: string;
}

/** The order results appear in, as the sites answer. */
export class SearchLayout<Item extends Identified> {
	private seen = new Set<string>();
	private waiting: { item: Item; score: number }[] = [];

	/** Whether an item is already on screen or waiting for its place. */
	has(id: string): boolean {
		return this.seen.has(id);
	}

	/** Counts an item shown elsewhere on the page, so results don't repeat it. */
	claim(id: string) {
		this.seen.add(id);
	}

	/**
	 * Takes part of a site's answer with the scores of its results; they wait
	 * for release. A result without a score ranks last.
	 */
	add(items: Item[], scores: ReadonlyMap<string, number>) {
		for (const item of items) {
			if (this.seen.has(item.id)) continue;
			this.seen.add(item.id);
			let score = scores.get(item.id);
			if (score === undefined) score = 0;
			this.waiting.push({ item, score });
		}
	}

	/** Returns every waiting result, best first, and empties the wait. */
	release(): Item[] {
		const released = [...this.waiting].sort((first, second) => second.score - first.score);
		this.waiting = [];
		return released.map((entry) => entry.item);
	}

	/** Whether results are waiting for release. */
	get hasWaiting(): boolean {
		return this.waiting.length > 0;
	}
}
