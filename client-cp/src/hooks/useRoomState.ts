import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { apiClient } from "../services/apiClient";
import type { Room } from "../types/auth";

const DEFAULT_POLL_INTERVAL = 10000;

export function useRoomState(
	roomId: string,
	token?: string | null,
	enabled = true,
	interval = DEFAULT_POLL_INTERVAL,
) {
	const queryClient = useQueryClient();

	const roomQuery = useQuery({
		queryKey: ["room", roomId],
		queryFn: async () => {
			if (token) {
				return apiClient.get<Room>(
					`/rooms/join?token=${encodeURIComponent(token)}`,
				);
			}
			return apiClient.get<Room>(`/rooms/${roomId}`);
		},
		refetchInterval: enabled ? interval : false,
		retry: false,
		enabled: enabled && !!roomId,
	});

	// Invalidate room query when component unmounts
	useEffect(() => {
		return () => {
			queryClient.invalidateQueries({ queryKey: ["room", roomId] });
		};
	}, [queryClient, roomId]);

	return {
		room: roomQuery.data,
		isLoading: roomQuery.isLoading,
		isError: roomQuery.isError,
		error: roomQuery.error,
	};
}
