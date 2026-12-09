export const CE_ART_PREFIX='assets/games/crazy-eights/';
export const CE_ART=Object.freeze({
  "avatars/avatar-01-moss-cap.png": {
    "bytes": 240658,
    "blob": "16780c9c3144f4729e7cca2316d9bf88fdb34b1b"
  },
  "avatars/avatar-02-leaf-bandana.png": {
    "bytes": 212783,
    "blob": "46cc081ac2d26306d9836f8f7ead4d67cee8612e"
  },
  "avatars/avatar-03-gold-hoops.png": {
    "bytes": 205277,
    "blob": "fce6e050796d3be0c1a97f4c3a783b0c93ec27f5"
  },
  "avatars/avatar-04-amber-glasses.png": {
    "bytes": 187937,
    "blob": "8f13f6d10086b292ca8baaaac3babb32dad31aba"
  },
  "avatars/avatar-05-burgundy-scarf.png": {
    "bytes": 217175,
    "blob": "ac565701fa4e1736947ce991a0011124624dd778"
  },
  "avatars/avatar-06-rust-cap.png": {
    "bytes": 221728,
    "blob": "3c8c8dcefb0ccf1e083ed39ab28c8710ee632de9"
  },
  "avatars/avatar-07-silver-glasses.png": {
    "bytes": 228481,
    "blob": "d3ff065bb3b1357e65267069446d1444d60591fd"
  },
  "avatars/avatar-08-long-braids.png": {
    "bytes": 198207,
    "blob": "27713cd1f6ce4812635b263036ab62cc739452dc"
  },
  "avatars/avatar-09-ochre-beanie.png": {
    "bytes": 223560,
    "blob": "9c5122f5032293e43b4481787b31078da65d1308"
  },
  "avatars/avatar-10-plum-jacket.png": {
    "bytes": 216537,
    "blob": "d3951a09c603a7cd69af5566b049e28f325108ef"
  },
  "avatars/avatar-11-teal-undercut.png": {
    "bytes": 197999,
    "blob": "f444d8942300bbf5d60eccf4f35209fabc02bba3"
  },
  "avatars/avatar-12-brown-flat-cap.png": {
    "bytes": 224400,
    "blob": "78f6dae93e66b56f94dab100ac88ca1332db80eb"
  },
  "avatars/avatar-ash-table.png": {
    "bytes": 158943,
    "blob": "5db57bc675f9413f40461b946975a664752dec4e"
  },
  "avatars/avatar-moss-table.png": {
    "bytes": 171171,
    "blob": "de51d84211a156fcfa8c37564d5b12b44d574ccd"
  },
  "cards/card-back.png": {
    "bytes": 189059,
    "blob": "f0c678f3e9d76f58154ee28566357ca6897688f1"
  },
  "cards/card-face-template.png": {
    "bytes": 94091,
    "blob": "973ea6f5d9dbdc9de13b0692ef6e1f3311e09ada"
  },
  "crazy-eights-wallpaper.png": {
    "bytes": 2342509,
    "blob": "4b788f2860b5f9eba3cab71e20b36ea489da26d2"
  },
  "logos/crazy-eights-emblem-eight.png": {
    "bytes": 197876,
    "blob": "67acada1e60e595c6ace6d1738f291d5a6afc786"
  },
  "logos/crazy-eights-wordmark-compact.png": {
    "bytes": 128757,
    "blob": "a66b021f7c2eb2abe17ef2361265a96522b56296"
  },
  "logos/crazy-eights-wordmark-primary.png": {
    "bytes": 804594,
    "blob": "3c88d0efd08595247b70c4f6cb75bf7c08c71ef8"
  },
  "suits/suit-clubs.png": {
    "bytes": 87946,
    "blob": "0beb31beca57a32f9601fee5af3b690c9a058b39"
  },
  "suits/suit-diamonds.png": {
    "bytes": 73980,
    "blob": "14435182104875d79130d756379de97941604bbd"
  },
  "suits/suit-hearts.png": {
    "bytes": 95705,
    "blob": "86893630a2cd43f29ba3ade787d8f987dfb8ed58"
  },
  "suits/suit-spades.png": {
    "bytes": 82664,
    "blob": "f53609f27ee727e1a16c82dc0f3b282bb27f9e80"
  },
  "table/discard-tray.png": {
    "bytes": 112102,
    "blob": "af134377c38745a306ec6a90a39c8b3e7da9678e"
  },
  "table/draw-stack.png": {
    "bytes": 185940,
    "blob": "eda82df0505c3fded4955bd05611b57b367669e7"
  },
  "ui/badge-active-suit.png": {
    "bytes": 74463,
    "blob": "9237933104fdd3b452fcea7fe6838525394672b5"
  },
  "ui/button-primary.png": {
    "bytes": 95539,
    "blob": "030c5933fe7a30859c04b5b1b6ed1d1cdcf7f13f"
  }
});
export const CE_ART_BYTES=7470081;
export const CE_AVATARS=Object.freeze(Object.keys(CE_ART).filter(n=>n.startsWith('avatars/')));
export function ceArtUrl(name){if(!Object.hasOwn(CE_ART,name))throw Error('Unknown Crazy Eights artwork');return '/'+CE_ART_PREFIX+name;}
