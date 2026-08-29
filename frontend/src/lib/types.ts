export interface Stream {
	url: string;
}

export interface SportsEvent {
	start: string;
	sport: string;
	competition: string;
	title: string;
	streams: Stream[];
}

export interface EventsResponse {
	status: string;
	data: SportsEvent[];
}

export interface ResolveResponse {
	status: string;
	data: { url: string };
}
