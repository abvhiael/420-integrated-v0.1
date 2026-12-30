/* Exact canonical FF-01 profile, verified against docs fixture in test. */
const rawProfile = {
  "id": "45s-atlantic-v1",
  "version": "1.0.0",
  "cardId": "rank followed by uppercase physical suit",
  "deck": [
    "AC",
    "2C",
    "3C",
    "4C",
    "5C",
    "6C",
    "7C",
    "8C",
    "9C",
    "10C",
    "JC",
    "QC",
    "KC",
    "AD",
    "2D",
    "3D",
    "4D",
    "5D",
    "6D",
    "7D",
    "8D",
    "9D",
    "10D",
    "JD",
    "QD",
    "KD",
    "AH",
    "2H",
    "3H",
    "4H",
    "5H",
    "6H",
    "7H",
    "8H",
    "9H",
    "10H",
    "JH",
    "QH",
    "KH",
    "AS",
    "2S",
    "3S",
    "4S",
    "5S",
    "6S",
    "7S",
    "8S",
    "9S",
    "10S",
    "JS",
    "QS",
    "KS"
  ],
  "configurations": [
    {
      "seats": 2,
      "teams": [
        0,
        1
      ],
      "stockAfterReveal": 41
    },
    {
      "seats": 3,
      "teams": [
        0,
        1,
        2
      ],
      "stockAfterReveal": 36
    },
    {
      "seats": 4,
      "teams": [
        0,
        1,
        0,
        1
      ],
      "stockAfterReveal": 31
    },
    {
      "seats": 5,
      "teams": [
        0,
        1,
        2,
        3,
        4
      ],
      "stockAfterReveal": 26
    },
    {
      "seats": 6,
      "teams": [
        0,
        1,
        0,
        1,
        0,
        1
      ],
      "stockAfterReveal": 21
    },
    {
      "seats": 8,
      "teams": [
        0,
        1,
        0,
        1,
        0,
        1,
        0,
        1
      ],
      "stockAfterReveal": 11
    },
    {
      "seats": 10,
      "teams": [
        0,
        1,
        0,
        1,
        0,
        1,
        0,
        1,
        0,
        1
      ],
      "stockAfterReveal": 1
    }
  ],
  "defaultSeats": 4,
  "target": 45,
  "trumpOrder": {
    "C": [
      "5C",
      "JC",
      "AH",
      "AC",
      "KC",
      "QC",
      "2C",
      "3C",
      "4C",
      "6C",
      "7C",
      "8C",
      "9C",
      "10C"
    ],
    "D": [
      "5D",
      "JD",
      "AH",
      "AD",
      "KD",
      "QD",
      "10D",
      "9D",
      "8D",
      "7D",
      "6D",
      "4D",
      "3D",
      "2D"
    ],
    "H": [
      "5H",
      "JH",
      "AH",
      "KH",
      "QH",
      "10H",
      "9H",
      "8H",
      "7H",
      "6H",
      "4H",
      "3H",
      "2H"
    ],
    "S": [
      "5S",
      "JS",
      "AH",
      "AS",
      "KS",
      "QS",
      "2S",
      "3S",
      "4S",
      "6S",
      "7S",
      "8S",
      "9S",
      "10S"
    ]
  },
  "plainOrder": {
    "C": [
      "KC",
      "QC",
      "JC",
      "AC",
      "2C",
      "3C",
      "4C",
      "5C",
      "6C",
      "7C",
      "8C",
      "9C",
      "10C"
    ],
    "D": [
      "KD",
      "QD",
      "JD",
      "10D",
      "9D",
      "8D",
      "7D",
      "6D",
      "5D",
      "4D",
      "3D",
      "2D",
      "AD"
    ],
    "H": [
      "KH",
      "QH",
      "JH",
      "10H",
      "9H",
      "8H",
      "7H",
      "6H",
      "5H",
      "4H",
      "3H",
      "2H"
    ],
    "S": [
      "KS",
      "QS",
      "JS",
      "AS",
      "2S",
      "3S",
      "4S",
      "5S",
      "6S",
      "7S",
      "8S",
      "9S",
      "10S"
    ]
  },
  "defaults": {
    "scoring": "trick-bonus",
    "finish": "hand-threshold",
    "robbing": true,
    "renege": true,
    "voluntaryTrump": true,
    "aceHigh": false,
    "doubleSweep": false,
    "dealPackets": [
      3,
      2
    ]
  },
  "presets": {
    "atlantic": {
      "scoring": "trick-bonus",
      "finish": "hand-threshold",
      "robbing": true,
      "renege": true,
      "voluntaryTrump": true,
      "aceHigh": false,
      "doubleSweep": false,
      "dealPackets": [
        3,
        2
      ]
    },
    "plain-tricks": {
      "scoring": "tricks",
      "finish": "hand-threshold",
      "robbing": true,
      "renege": true,
      "voluntaryTrump": true,
      "aceHigh": false,
      "doubleSweep": false,
      "dealPackets": [
        3,
        2
      ]
    },
    "historic-majority": {
      "scoring": "majority",
      "finish": "hand-threshold",
      "robbing": true,
      "renege": true,
      "voluntaryTrump": true,
      "aceHigh": false,
      "doubleSweep": false,
      "dealPackets": [
        3,
        2
      ]
    },
    "net-difference": {
      "scoring": "difference",
      "finish": "hand-threshold",
      "robbing": true,
      "renege": true,
      "voluntaryTrump": true,
      "aceHigh": false,
      "doubleSweep": false,
      "dealPackets": [
        3,
        2
      ]
    }
  },
  "options": {
    "scoring": [
      "trick-bonus",
      "tricks",
      "majority",
      "difference"
    ],
    "finish": [
      "hand-threshold",
      "immediate",
      "exact"
    ],
    "dealPackets": [
      [
        3,
        2
      ],
      [
        2,
        3
      ]
    ],
    "boolean": [
      "robbing",
      "renege",
      "voluntaryTrump",
      "aceHigh",
      "doubleSweep"
    ]
  },
  "constraints": [
    "majority and difference require exactly two scoring sides",
    "immediate requires tricks scoring and doubleSweep=false",
    "exact overshoot forfeits that side's hand award",
    "no auction, kitty, or jokers"
  ]
};

function freezeProfile(value) {
  if (value && typeof value === 'object') { Object.values(value).forEach(freezeProfile); Object.freeze(value); }
  return value;
}
export const profile = freezeProfile(rawProfile);
