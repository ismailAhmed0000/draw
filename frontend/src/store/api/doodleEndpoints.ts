import { apiSlice } from './apiSlice';
import { Doodle, DoodleData } from '../../types/api';

export const doodleApi = apiSlice.injectEndpoints({
  endpoints: builder => ({
    getDoodleRange: builder.query<Doodle[], { start: string; end: string }>({
      query: ({ start, end }) => `/doodles?start=${start}&end=${end}`,
      transformResponse: (response: { doodles: Doodle[] }) => response.doodles,
      providesTags: (result = []) => [
        ...result.map(d => ({ type: 'Doodle' as const, id: d.date })),
        { type: 'Doodle' as const, id: 'LIST' },
      ],
    }),
    getDoodle: builder.query<Doodle, string>({
      query: date => `/doodles/${date}`,
      providesTags: (_r, _e, date) => [{ type: 'Doodle', id: date }],
    }),
    upsertDoodle: builder.mutation<Doodle, { date: string; data: DoodleData }>({
      query: ({ date, data }) => ({
        url: `/doodles/${date}`,
        method: 'PUT',
        body: { data },
      }),
      invalidatesTags: (_r, _e, { date }) => [
        { type: 'Doodle', id: date },
        { type: 'Doodle', id: 'LIST' },
      ],
    }),
    deleteDoodle: builder.mutation<void, string>({
      query: date => ({ url: `/doodles/${date}`, method: 'DELETE' }),
      invalidatesTags: (_r, _e, date) => [
        { type: 'Doodle', id: date },
        { type: 'Doodle', id: 'LIST' },
      ],
    }),
  }),
});

export const {
  useGetDoodleRangeQuery,
  useGetDoodleQuery,
  useUpsertDoodleMutation,
  useDeleteDoodleMutation,
} = doodleApi;
