import { requires } from "@/lib/errors";
import { type Clock, MemoryTable, newId, systemClock, type Table } from "@/lib/table";

export interface CommunityRow { id: string; name: string; location: string; createdAt: Date }
export interface DomainRow { id: string; community: string; emailDomain: string }
export interface MembershipRow { id: string; user: string; community: string; joinedAt: Date }

export function createCommunity(opts: { communities?: Table<CommunityRow>; domains?: Table<DomainRow>; memberships?: Table<MembershipRow>; now?: Clock } = {}) {
  const cs = opts.communities ?? new MemoryTable<CommunityRow>();
  const ds = opts.domains ?? new MemoryTable<DomainRow>();
  const ms = opts.memberships ?? new MemoryTable<MembershipRow>();
  const now = opts.now ?? systemClock;
  const domainRow = async (d: string) => (await ds.all()).find((x) => x.emailDomain === d.toLowerCase());
  return {
    async create(name: string, location: string) {
      requires(name.trim() !== "" && location.trim() !== "", "INVALID", "name dan location wajib");
      requires(!(await cs.all()).some((c) => c.name === name), "CONFLICT", "Nama komunitas sudah ada");
      return (await cs.insert({ id: newId(), name, location, createdAt: now() })).id;
    },
    async addDomain(communityId: string, emailDomain: string) {
      requires(await cs.get(communityId), "NOT_FOUND", "Komunitas tidak ada");
      requires(emailDomain.trim() !== "", "INVALID", "emailDomain wajib");
      requires(!(await domainRow(emailDomain)), "CONFLICT", "Domain sudah terdaftar");
      await ds.insert({ id: newId(), community: communityId, emailDomain: emailDomain.toLowerCase() });
    },
    async joinByDomain(user: string, emailDomain: string) {
      const d = await domainRow(emailDomain);
      requires(d, "NOT_FOUND", "Domain tidak cocok dengan komunitas");
      requires(!(await ms.all()).some((m) => m.user === user && m.community === d.community), "CONFLICT", "Sudah menjadi anggota");
      await ms.insert({ id: newId(), user, community: d.community, joinedAt: now() });
    },
    async leave(user: string, communityId: string) {
      const m = (await ms.all()).find((x) => x.user === user && x.community === communityId);
      requires(m, "NOT_FOUND", "Bukan anggota komunitas ini");
      await ms.remove(m.id);
    },
    async members(communityId: string) {
      requires(await cs.get(communityId), "NOT_FOUND", "Komunitas tidak ada");
      return (await ms.all()).filter((m) => m.community === communityId).map((m) => m.user);
    },
    async matchesDomain(emailDomain: string) { return !!(await domainRow(emailDomain)); },
    async communityOf(user: string) {
      const ids = (await ms.all()).filter((m) => m.user === user).map((m) => m.community);
      return (await cs.all()).filter((c) => ids.includes(c.id));
    },
    async fellowMembers(user: string) {
      const mine = (await ms.all()).filter((m) => m.user === user).map((m) => m.community);
      return [...new Set((await ms.all()).filter((m) => mine.includes(m.community)).map((m) => m.user))];
    },
    async removeUser(user: string) {
      for (const m of await ms.all()) if (m.user === user) await ms.remove(m.id);
    },
  };
}
export type Community = ReturnType<typeof createCommunity>;
