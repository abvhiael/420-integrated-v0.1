// HR-1 source allowlist. No unregistered assets or traversal.
export const HR_PREFIX='/assets/games/hearts/';
export const HR_ART=Object.freeze(Object.fromEntries(Object.entries({
  "avatar-benny-beaver.png": {
    "bytes": 136979,
    "blob": "a23bad3bf5f31801fc330f3d6a425e3342c008c6"
  },
  "avatar-buddy-badger.png": {
    "bytes": 137643,
    "blob": "cd7d1f0aff1cd4c5ffee6f99e7535e16b7627cbf"
  },
  "avatar-catastrophe-jack.png": {
    "bytes": 141158,
    "blob": "4cbe5e4b2934fc0a5206236b0ec928665864ddef"
  },
  "avatar-fox-mulderp.png": {
    "bytes": 130499,
    "blob": "fa1b1cb1c9117208fe2e120e93a76ae36902335a"
  },
  "avatar-marigold-marten.png": {
    "bytes": 137601,
    "blob": "f8db209c29a3755c99c9ccab5b107f38ce70068e"
  },
  "avatar-molasses-mortimer.png": {
    "bytes": 138667,
    "blob": "718982daf03da2e6653bba83c18b5c6396a13047"
  },
  "avatar-ophelia-opossum.png": {
    "bytes": 138058,
    "blob": "6c78a3f3617c4095bea724a3cea9f1ca0f7a9719"
  },
  "avatar-possum-malone.png": {
    "bytes": 137289,
    "blob": "f8ff08270f0a5cc9b3e4b01408de6bd2f1820a34"
  },
  "avatar-prairie-dawn.png": {
    "bytes": 135948,
    "blob": "ad3797f95816c01cc685187b643d7ba5a30ef68b"
  },
  "avatar-prickly-pete.png": {
    "bytes": 142726,
    "blob": "e690156f981d731fc335eed15f977a49b6394e7b"
  },
  "avatar-racket-raccoon.png": {
    "bytes": 139023,
    "blob": "d08ec55f2a46fc542aa0b09978265e00955ee5a7"
  },
  "avatar-skunky-brewster.png": {
    "bytes": 133983,
    "blob": "3f9a2c0b00862f399eb959777f9839f3e7ef74fc"
  },
  "card-clubs-10.png": {
    "bytes": 172268,
    "blob": "07505342a12a7b634e1f2c5b3bfed40ee9158486"
  },
  "card-clubs-2.png": {
    "bytes": 142728,
    "blob": "75f2a419d67de3d872e31ea58b4dca8716f2f158"
  },
  "card-clubs-3.png": {
    "bytes": 135786,
    "blob": "a511eed963b8f3fbbc988a56da385bcd23059b1c"
  },
  "card-clubs-4.png": {
    "bytes": 138117,
    "blob": "3f5f78ebbc396b6bf8ec944fea811e0b495b0e94"
  },
  "card-clubs-5.png": {
    "bytes": 138678,
    "blob": "5d1cbccad9fb3a9c0700f5b50de3e92c719e65b4"
  },
  "card-clubs-6.png": {
    "bytes": 141523,
    "blob": "f3a8aa4b4957ea948e72298470cf0921cdf2339f"
  },
  "card-clubs-7.png": {
    "bytes": 138364,
    "blob": "be3715ce245e091e4511b0731444d620d5fa34cc"
  },
  "card-clubs-8.png": {
    "bytes": 158947,
    "blob": "0e983551512dd6fb60329f29aa236d32205660d1"
  },
  "card-clubs-9.png": {
    "bytes": 159385,
    "blob": "4dd6960c77419b53e084f935327a0a7f464a0df7"
  },
  "card-clubs-a.png": {
    "bytes": 216432,
    "blob": "ccda61a07b6089e78e5c67ce46e155a349e83b0c"
  },
  "card-clubs-j.png": {
    "bytes": 229808,
    "blob": "7ea52cd398ad5b9eff2f0234b7cb58d928401cc7"
  },
  "card-clubs-k.png": {
    "bytes": 240613,
    "blob": "626ff4b1708469d4ffe3b8ab3e42c40a2fed32ab"
  },
  "card-clubs-q.png": {
    "bytes": 224987,
    "blob": "2755318217045c384e03407835cda86bfb5d1aad"
  },
  "card-diamonds-10.png": {
    "bytes": 164056,
    "blob": "a3f5ae5a3682fb333d9089da85b7398486cd05a5"
  },
  "card-diamonds-2.png": {
    "bytes": 163727,
    "blob": "53c3c191ef64d8745525e64ed03de1b5186e1b44"
  },
  "card-diamonds-3.png": {
    "bytes": 164072,
    "blob": "345e283ab8030fcac64bc3448c9708b795c4e956"
  },
  "card-diamonds-4.png": {
    "bytes": 162658,
    "blob": "6c2fbd4e123cefeaf24dc2f29b05576ac38cf370"
  },
  "card-diamonds-5.png": {
    "bytes": 161053,
    "blob": "f489e36a8b717ce77fd6dd2d175883bfdc40f74a"
  },
  "card-diamonds-6.png": {
    "bytes": 160000,
    "blob": "699792d7144c9781d811be9050fe063f20346094"
  },
  "card-diamonds-7.png": {
    "bytes": 164212,
    "blob": "363d7a1b6bc82cc2930d9b681247668a6fce5abb"
  },
  "card-diamonds-8.png": {
    "bytes": 162115,
    "blob": "f3e43ec200ed7a08f49be229ead60157458bee09"
  },
  "card-diamonds-9.png": {
    "bytes": 163685,
    "blob": "65ffd0324eaa85ebe6c48e7c2edba8c0822eeefb"
  },
  "card-diamonds-a.png": {
    "bytes": 186616,
    "blob": "785e6c30b07ebbc395a1d7262bb5710042ac1b9a"
  },
  "card-diamonds-j.png": {
    "bytes": 188033,
    "blob": "6c2da1eb5671edc86d5f327c24c0ca845251a988"
  },
  "card-diamonds-k.png": {
    "bytes": 218606,
    "blob": "51f213ad55e4e2c068667fb7200a7bd79c62f014"
  },
  "card-diamonds-q.png": {
    "bytes": 207019,
    "blob": "b17ae333662c67e61ceee860a57d013aa5b44e40"
  },
  "card-hearts-10.png": {
    "bytes": 199255,
    "blob": "8c33b2621f16f6731b8852ef4cefb4d4f30b0455"
  },
  "card-hearts-2.png": {
    "bytes": 174239,
    "blob": "62e5408f80f7dc9ed977084ce89c2c715d3f9eb6"
  },
  "card-hearts-3.png": {
    "bytes": 174704,
    "blob": "0e78b24610e2b4797065520fef7ae2c61bd2aa37"
  },
  "card-hearts-4.png": {
    "bytes": 185269,
    "blob": "2ff38b8602ab286d07fefd79fc05aebc3ec72032"
  },
  "card-hearts-5.png": {
    "bytes": 187693,
    "blob": "cc446ed2644910941fedb3088a3e2d41db03e13d"
  },
  "card-hearts-6.png": {
    "bytes": 182860,
    "blob": "e9d7f509abcfac965af1048905871f413479fa24"
  },
  "card-hearts-7.png": {
    "bytes": 173318,
    "blob": "22b3cb8676dd54e8621703fffcd543d83a32b3a8"
  },
  "card-hearts-8.png": {
    "bytes": 200349,
    "blob": "fa34a633c34bb499c21ab3def4ea2fe3069ea3c2"
  },
  "card-hearts-9.png": {
    "bytes": 198915,
    "blob": "6de0743053cbeacef7b7ac67076447bc862964bb"
  },
  "card-hearts-a.png": {
    "bytes": 195352,
    "blob": "4e63422d495fae385507e6f8ffeca1ffbb60f3b2"
  },
  "card-hearts-j.png": {
    "bytes": 222773,
    "blob": "5cbbf681bcde0082f5400a6848fa84c0d45d0454"
  },
  "card-hearts-k.png": {
    "bytes": 240146,
    "blob": "ff909855141c9811f593a0de8ab7b3232f08c4e8"
  },
  "card-hearts-q.png": {
    "bytes": 243490,
    "blob": "f0983009f9936ee98acf9542a33ee1e05f804953"
  },
  "card-spades-10.png": {
    "bytes": 173593,
    "blob": "d813c09a286571271f71a8f523e948b7664d2c40"
  },
  "card-spades-2.png": {
    "bytes": 162071,
    "blob": "c838520e8866ab904c97de81c2c27578ae35f69a"
  },
  "card-spades-3.png": {
    "bytes": 159050,
    "blob": "1d461e1e163ad8f8040575a1661e733c13060ef3"
  },
  "card-spades-4.png": {
    "bytes": 152779,
    "blob": "8c3751441e92a6ab2e77c0fe61e31008ee7dab0f"
  },
  "card-spades-5.png": {
    "bytes": 156588,
    "blob": "ecc1add43688df09e1093486817377911bc8bd37"
  },
  "card-spades-6.png": {
    "bytes": 159144,
    "blob": "4baa18662a71de51241f3bd3b219ae09ca74bbbf"
  },
  "card-spades-7.png": {
    "bytes": 166180,
    "blob": "6ea50f7db22d60c5afd0f7c388c1eb075fcb4165"
  },
  "card-spades-8.png": {
    "bytes": 165609,
    "blob": "422b332f39c472b1bcca723adedf9815395c1a4a"
  },
  "card-spades-9.png": {
    "bytes": 172967,
    "blob": "82e36b8ab679613691a8c4b1243c3c3be75b74f0"
  },
  "card-spades-a.png": {
    "bytes": 203438,
    "blob": "d756b3c4241503a846ec895154be199e47429b26"
  },
  "card-spades-j.png": {
    "bytes": 235074,
    "blob": "a63a9329df7d7675ef95edf85eebafdb6003d628"
  },
  "card-spades-k.png": {
    "bytes": 246080,
    "blob": "a16fa9facdcaa963947452b25be0145b5e31155e"
  },
  "card-spades-q.png": {
    "bytes": 237068,
    "blob": "7d69c0ba927d1fb5025159dc9d366c9d0f77df4a"
  },
  "hearts-logo.png": {
    "bytes": 2287435,
    "blob": "e1d3c7a426573dcfcf97578cab3bd6900154b1fe"
  },
  "hearts-wallpaper.png": {
    "bytes": 3928769,
    "blob": "6a1290fe8bb5fe091b7a54fe01453b0e44d71002"
  }
}).map(([name,pin])=>[name,Object.freeze(pin)])));
export const HR_NAMES=Object.freeze(Object.keys(HR_ART));
export function heartsArt(name){if(!Object.hasOwn(HR_ART,name)) throw Error('Unregistered Hearts artwork');return HR_PREFIX+name;}
