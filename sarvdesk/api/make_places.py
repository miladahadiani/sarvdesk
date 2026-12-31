"""Makes the small file behind the map from DB-IP's free list of cities (CC BY 4.0, https://db-ip.com).

    python3 make_places.py dbip-city-ipv4.mmdb places.bin

The file: "SDPLACE1", the number of ranges and the length of the places as uint32, the first address of each range,
the number of its place (0: unknown), and the places as JSON: [city, region, country, latitude, longitude].
Everything little endian.
"""
import array, collections, json, re, struct, sys
import maxminddb

spots, places, number = collections.defaultdict(collections.Counter), [None], {}
starts, of = array.array("I"), array.array("I")
end = 0
for net, d in maxminddb.open_database(sys.argv[1]):
    if net.version != 4:
        continue
    # Districts of one city are one place.
    city = re.sub(r"\s*\(.*\)$", "", d.get("city") or "").strip()
    key = (city, d.get("state1") or "", d.get("country_code") or "")
    if d.get("latitude") is None or not (city or key[1]):
        n = 0
    else:
        n = number.setdefault(key, len(places))
        if n == len(places):
            places.append(key)
        spots[n][round(d["latitude"], 2), round(d["longitude"], 2)] += net.num_addresses
    first = int(net.network_address)
    if first != end and (not of or of[-1]):
        starts.append(end), of.append(0)
    if not of or of[-1] != n:
        starts.append(first), of.append(n)
    end = first + net.num_addresses
if end < 2**32 and of[-1]:
    starts.append(end), of.append(0)
assert list(starts[:9]) == sorted(starts[:9]) and starts.itemsize == 4 and sys.byteorder == "little"
table = json.dumps([["", "", "", 0, 0]] + [[*p, *spots[i + 1].most_common(1)[0][0]] for i, p in enumerate(places[1:])], ensure_ascii=False, separators=(",", ":")).encode()
with open(sys.argv[2], "wb") as f:
    f.write(b"SDPLACE1" + struct.pack("<II", len(starts), len(table)) + starts.tobytes() + of.tobytes() + table)
print(len(starts), "ranges,", len(places) - 1, "places")
