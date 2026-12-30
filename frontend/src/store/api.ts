import {
  type BaseQueryFn,
  createApi,
  type FetchArgs,
  fetchBaseQuery,
  type FetchBaseQueryError,
} from "@reduxjs/toolkit/query/react";
import { toast } from "sonner";
import type { Problem } from "@/lib/problem";
import type * as T from "@/lib/types";

const raw = fetchBaseQuery({ baseUrl: "/api", credentials: "same-origin" });

function problemOf(e: FetchBaseQueryError): Problem {
  if (typeof e.status === "number") {
    const data = e.data as
      | { message?: unknown; field?: unknown }
      | null
      | undefined;
    if (data && typeof data.message === "string")
      return {
        status: e.status,
        message: data.message,
        ...(typeof data.field === "string" &&
          data.field && { field: data.field }),
      };
      
    return {
      status: e.status,
      message:
        e.status >= 500
          ? "Latchkey does not answer right now. Try again in a moment."
          : "That did not work. Try again.",
    };
  }
  return {
    status: 0,
    message: "No connection. Check your network and try again.",
  };
}

/** fetchBaseQuery, with errors turned into words a person can read. */
const baseQuery: BaseQueryFn<string | FetchArgs, unknown, Problem> = async (
  args,
  call,
  extra,
) => {
  const { data, error, meta } = await raw(args, call, extra);
  if (error?.status === 401 && !/^(me|enter)$/.test(call.endpoint))
    call.dispatch(api.util.invalidateTags(["Me"]));
  return error ? { error: problemOf(error), meta } : { data, meta };
};

/** Leaves out empty filters, so the same question always has the same cache entry. */
const get = (url: string, o: object = {}) => ({
  url,
  params: Object.fromEntries(
    Object.entries(o)
      .filter(
        ([, v]) =>
          v !== undefined &&
          v !== "" &&
          v !== 0 &&
          v !== false &&
          !(Array.isArray(v) && !v.length),
      )
      .map(([k, v]) => [k, String(v)]),
  ),
});
const send =
  (method: string) =>
  (url: string, body: unknown = {}) => ({ url, method, body });
const [post, put, del] = [send("POST"), send("PUT"), send("DELETE")];

export type Filter = Partial<Omit<T.Search, "perks">> & { perks?: string[] };
export type Draft = T.Draft;
type Dates = { from: string; to: string };

const tags = [
  "Me",
  "Home",
  "Trip",
  "Calendar",
  "Bill",
  "Money",
  "Waiting",
  "Key",
  "Thread",
  "Notice",
  "Advice",
  "List",
] as const;
type Tag = (typeof tags)[number];

/*
 * One API for the whole app. A query says which data it shows (providesTags). The gateway hears every event on Kafka and
 * tells this browser over a live connection which data has changed. RTK Query then loads what is on the screen again.
 */
export const api = createApi({
  reducerPath: "api",
  baseQuery,
  tagTypes: tags,
  refetchOnReconnect: true,
  keepUnusedDataFor: 120,
  endpoints: (b) => ({
    /* People */
    me: b.query<T.Me | null, void>({
      async queryFn(_, __, ___, ask) {
        const { data, error } = await ask("/me");
        return error && error.status !== 401
          ? { error }
          : { data: (data as T.Me) ?? null };
      },
      providesTags: ["Me"],
    }),
    enter: b.mutation<T.Me, { email: string; password: string }>({
      query: (x) => post("/session", x),
    }),
    join: b.mutation<T.Me, { name: string; email: string; password: string }>({
      query: (x) => post("/people", x),
    }),
    leave: b.mutation<T.Done, void>({ query: () => del("/session") }),
    changeMe: b.mutation<T.Me, T.Change>({
      query: (x) => put("/me", x),
      invalidatesTags: ["Me"],
    }),
    becomeHost: b.mutation<T.Me, void>({
      query: () => post("/me/host"),
      invalidatesTags: ["Me"],
    }),

    /* Homes */
    towns: b.query<T.Town[], void>({
      query: () => "/towns",
      keepUnusedDataFor: 600,
    }),
    trends: b.query<T.Trend[], void>({
      query: () => "/trends",
      keepUnusedDataFor: 600,
    }),
    homes: b.query<T.Results, Filter>({
      query: (f) => get("/homes", f),
      providesTags: ["Home", "Calendar"],
    }),
    wish: b.query<T.WordsWish, string>({
      query: (text) => get("/wish", { text }),
    }),
    home: b.query<T.HomePage, string>({
      query: (id) => `/homes/${id}`,
      providesTags: ["Home"],
    }),
    reviews: b.query<T.Reviews, string>({
      query: (id) => `/homes/${id}/reviews`,
      providesTags: ["Home"],
    }),
    review: b.mutation<
      T.Review,
      {
        id: string;
        tripId: string;
        stars: number;
        text: string;
        right: boolean;
      }
    >({
      query: ({ id, ...x }) => post(`/homes/${id}/reviews`, x),
      invalidatesTags: ["Trip", "Home"],
    }),
    ask: b.query<{ text: string }, { id: string; text: string }>({
      query: ({ id, text }) => get(`/homes/${id}/answer`, { text }),
    }),
    calendar: b.query<T.Calendar, string>({
      query: (id) => `/homes/${id}/calendar`,
      providesTags: ["Calendar", "Home"],
    }),
    offer: b.query<T.Offer, Dates & { id: string; guests: number }>({
      query: ({ id, ...x }) => get(`/homes/${id}/offer`, x),
      providesTags: ["Calendar", "Home"],
    }),

    /* Trips */
    book: b.mutation<T.Trip, T.Book>({
      query: (x) => post("/trips", x),
      invalidatesTags: ["Trip", "Calendar"],
    }),
    trips: b.query<T.Trip[], void>({
      query: () => "/trips",
      providesTags: ["Trip"],
    }),
    trip: b.query<T.TripPage, string>({
      query: (id) => `/trips/${id}`,
      providesTags: ["Trip"],
    }),
    cancel: b.mutation<T.TripPage, { id: string; why: string }>({
      query: ({ id, why }) => post(`/trips/${id}/cancel`, { why }),
      invalidatesTags: ["Trip", "Calendar", "Bill"],
    }),
    waiting: b.query<T.Waiting[], void>({
      query: () => "/waiting",
      providesTags: ["Waiting"],
    }),
    wait: b.mutation<T.Waiting[], T.InLine>({
      query: (x) => post("/waiting", x),
      invalidatesTags: ["Waiting"],
    }),
    leaveLine: b.mutation<T.Done, string>({
      query: (id) => del(`/waiting/${id}`),
      invalidatesTags: ["Waiting"],
    }),

    /* The key. "at" is /trips/… for the guest and /keys/… for a friend with a link. */
    key: b.query<T.Key, string>({ query: (at) => at, providesTags: ["Key"] }),
    open: b.mutation<T.Key, string>({
      query: (at) => post(`${at}/open`),
      invalidatesTags: ["Key"],
    }),
    shareKey: b.mutation<T.Key, { at: string; name: string }>({
      query: ({ at, name }) => post(`${at}/shares`, { name }),
      invalidatesTags: ["Key"],
    }),
    takeKey: b.mutation<T.Key, { at: string; token: string }>({
      query: ({ at, token }) => del(`${at}/shares/${token}`),
      invalidatesTags: ["Key"],
    }),

    /* Money */
    bill: b.query<T.Bill, string>({
      query: (id) => `/bills/${id}`,
      providesTags: ["Bill"],
    }),
    divide: b.mutation<T.Bill, { id: string; parts: T.Part[] }>({
      query: ({ id, parts }) => put(`/bills/${id}/shares`, { parts }),
      invalidatesTags: ["Bill"],
    }),
    payPage: b.query<T.PayPage, string>({
      query: (token) => `/pay/${token}`,
      providesTags: ["Bill"],
    }),
    pay: b.mutation<T.PayPage, T.MoneyCard>({
      query: ({ token, ...x }) => post(`/pay/${token}`, x),
      invalidatesTags: ["Bill", "Trip"],
    }),

    /* Lists */
    lists: b.query<T.List[], void>({
      query: () => "/lists",
      providesTags: ["List"],
    }),
    list: b.query<T.List, string>({
      query: (id) => `/lists/${id}`,
      providesTags: ["List"],
    }),
    addList: b.mutation<T.List, T.NewList>({
      query: (x) => post("/lists", x),
      invalidatesTags: ["List"],
    }),
    dropList: b.mutation<T.Done, string>({
      query: (id) => del(`/lists/${id}`),
      invalidatesTags: ["List"],
    }),
    keep: b.mutation<T.List, { id: string; homeId: string; on: boolean }>({
      query: ({ id, ...x }) => post(`/lists/${id}/homes`, x),
      invalidatesTags: ["List"],
    }),
    vote: b.mutation<
      T.List,
      { id: string; homeId: string; yes: boolean | null; me: string }
    >({
      query: ({ id, homeId, yes }) =>
        post(`/lists/${id}/votes`, { homeId, yes }),
      // The vote moves at once, and goes back if the server says no.
      async onQueryStarted(
        { id, homeId, yes, me },
        { dispatch, queryFulfilled },
      ) {
        const done = dispatch(
          api.util.updateQueryData("list", id, (d) => {
            const h = d.homes.find((x) => x.id === homeId);
            if (!h) return;
            h.yes = h.yes.filter((p) => p !== me);
            h.no = h.no.filter((p) => p !== me);
            if (yes !== null) (yes ? h.yes : h.no).push(me);
          }),
        );
        await queryFulfilled.catch(done.undo);
      },
      invalidatesTags: ["List"],
    }),
    invite: b.query<T.List, string>({ query: (token) => `/invites/${token}` }),
    joinList: b.mutation<T.List, string>({
      query: (token) => post(`/invites/${token}`),
      invalidatesTags: ["List"],
    }),

    /* Messages */
    threads: b.query<T.Thread[], void>({
      query: () => "/threads",
      providesTags: ["Thread"],
    }),
    thread: b.query<T.ThreadPage, string>({
      query: (id) => `/threads/${id}`,
      providesTags: ["Thread"],
      // Opening a conversation marks it as read, so the small number in the menu has to go down.
      async onQueryStarted(id, { dispatch, queryFulfilled }) {
        const ok = await queryFulfilled.catch(() => null);
        if (ok)
          dispatch(
            api.util.updateQueryData(
              "threads",
              undefined,
              (d) => void d.forEach((t) => t.id === id && (t.unread = 0)),
            ),
          );
      },
    }),
    write: b.mutation<T.ThreadPage, { homeId: string; text: string }>({
      query: (x) => post("/threads", x),
      invalidatesTags: ["Thread"],
    }),
    reply: b.mutation<T.ThreadPage, { id: string; text: string }>({
      query: ({ id, text }) => post(`/threads/${id}`, { text }),
      invalidatesTags: ["Thread"],
    }),
    notices: b.query<T.Notice[], void>({
      query: () => "/notices",
      providesTags: ["Notice"],
    }),
    seen: b.mutation<T.Done, void>({
      query: () => post("/notices/read"),
      invalidatesTags: ["Notice"],
    }),

    /* Hosting */
    hosted: b.query<T.Trip[], void>({
      query: () => "/host/trips",
      providesTags: ["Trip"],
    }),
    answer: b.mutation<T.TripPage, { id: string; yes: boolean; why: string }>({
      query: ({ id, ...x }) => post(`/trips/${id}/answer`, x),
      invalidatesTags: ["Trip"],
    }),
    earnings: b.query<T.Earnings, void>({
      query: () => "/host/earnings",
      providesTags: ["Money"],
    }),
    advice: b.query<T.Advice[], void>({
      query: () => "/host/advice",
      providesTags: ["Advice"],
    }),
    decide: b.mutation<T.Done, { id: string; yes: boolean }>({
      query: ({ id, yes }) => post(`/host/advice/${id}`, { yes }),
      invalidatesTags: ["Advice"],
    }),
    demand: b.query<T.Demand, string>({
      query: (id) => `/host/homes/${id}/demand`,
      providesTags: ["Home", "Calendar"],
    }),
    myHomes: b.query<T.Home[], void>({
      query: () => "/host/homes",
      providesTags: ["Home"],
    }),
    saveHome: b.mutation<T.Home, Draft>({
      query: ({ id, ...x }) =>
        id ? put(`/host/homes/${id}`, x) : post("/host/homes", x),
      invalidatesTags: ["Home"],
    }),
    setPrice: b.mutation<T.Home, Dates & { id: string; price: number }>({
      query: ({ id, ...x }) => put(`/host/homes/${id}/price`, x),
      invalidatesTags: ["Home"],
    }),
    block: b.mutation<T.Trip, Dates & { id: string; why: string }>({
      query: ({ id, ...x }) => post(`/host/homes/${id}/blocks`, x),
      invalidatesTags: ["Trip", "Calendar"],
    }),
    unblock: b.mutation<T.Done, string>({
      query: (id) => del(`/host/blocks/${id}`),
      invalidatesTags: ["Trip", "Calendar"],
    }),
    addPhoto: b.mutation<T.Photo, { data: string }>({
      query: (x) => post("/photos", x),
    }),
    guide: b.query<T.Guide, string>({
      query: (id) => `/host/homes/${id}/guide`,
      providesTags: ["Key"],
    }),
    setGuide: b.mutation<T.Guide, T.SetGuide>({
      query: ({ id, ...x }) => put(`/host/homes/${id}/guide`, x),
      invalidatesTags: ["Key"],
    }),
  }),
});

export const {
  useMeQuery,
  useEnterMutation,
  useJoinMutation,
  useLeaveMutation,
  useChangeMeMutation,
  useBecomeHostMutation,
  useTownsQuery,
  useTrendsQuery,
  useHomesQuery,
  useLazyWishQuery,
  useHomeQuery,
  useReviewsQuery,
  useReviewMutation,
  useLazyAskQuery,
  useCalendarQuery,
  useOfferQuery,
  useBookMutation,
  useTripsQuery,
  useTripQuery,
  useCancelMutation,
  useWaitingQuery,
  useWaitMutation,
  useLeaveLineMutation,
  useKeyQuery,
  useOpenMutation,
  useShareKeyMutation,
  useTakeKeyMutation,
  useBillQuery,
  useDivideMutation,
  usePayPageQuery,
  usePayMutation,
  useListsQuery,
  useListQuery,
  useAddListMutation,
  useDropListMutation,
  useKeepMutation,
  useVoteMutation,
  useInviteQuery,
  useJoinListMutation,
  useThreadsQuery,
  useThreadQuery,
  useWriteMutation,
  useReplyMutation,
  useNoticesQuery,
  useSeenMutation,
  useHostedQuery,
  useAnswerMutation,
  useEarningsQuery,
  useAdviceQuery,
  useDecideMutation,
  useDemandQuery,
  useMyHomesQuery,
  useSaveHomeMutation,
  useSetPriceMutation,
  useBlockMutation,
  useUnblockMutation,
  useAddPhotoMutation,
  useGuideQuery,
  useSetGuideMutation,
} = api;

/** Listens as long as the app is open. Gives back how to stop. */
export function listen(
  dispatch: (a: ReturnType<typeof api.util.invalidateTags>) => unknown,
  go: (link: string) => void,
) {
  const line = new EventSource("/api/live");
  let lost = false;
  line.onopen = () => {
    // Something may have happened while the line was cut.
    if (lost) dispatch(api.util.invalidateTags(tags.filter((t) => t !== "Me")));
    lost = false;
  };
  line.onerror = () => void (lost = true);
  line.onmessage = ({ data }) => {
    const n = JSON.parse(data as string) as T.News;
    dispatch(api.util.invalidateTags(n.tags as Tag[]));
    if (n.title)
      toast(n.title, {
        description: n.text,
        ...(n.link && {
          action: { label: "Open", onClick: () => go(n.link!) },
        }),
      });
  };
  return () => line.close();
}
