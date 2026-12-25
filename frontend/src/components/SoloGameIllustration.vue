<template>
  <div
    class="solo-illustration"
    :class="`solo-illustration--${variant}`"
    :style="artStyle"
    :data-variant="variant"
    data-testid="solo-game-illustration"
  >
    <svg
      class="solo-illustration__svg"
      viewBox="0 0 320 152"
      preserveAspectRatio="xMidYMid meet"
      aria-hidden="true"
      focusable="false"
    >
      <defs>
        <linearGradient :id="accentGradId" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" :stop-color="palette.accentTop" />
          <stop offset="100%" :stop-color="palette.accentBottom" />
        </linearGradient>
      </defs>

      <g>
        <!-- 1. Bible Books Order: warm wooden shelf, anchor books I & Omega, floating book -->
        <g v-if="variant === 'bible-order'" transform="translate(0 4)">
          <!-- Shelf & shadow -->
          <rect x="28" y="122" width="264" height="10" rx="5" fill="#B68A5C" />
          <rect x="28" y="129" width="264" height="5" rx="2.5" fill="#8C6239" opacity="0.55" />

          <!-- Left books + Anchor I -->
          <rect x="44" y="62" width="24" height="60" rx="4" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.6" />
          <rect x="49" y="70" width="14" height="3" rx="1.5" fill="#DCEBD9" />
          <rect x="49" y="109" width="14" height="3" rx="1.5" fill="#DCEBD9" />

          <rect x="70" y="52" width="28" height="70" rx="4" fill="#C95F38" stroke="#3E2F25" stroke-width="1.6" />
          <path d="M79 52v20l5-4 5 4V52" fill="#F6C86E" stroke="#3E2F25" stroke-width="1.2" />
          <text x="84" y="102" text-anchor="middle" font-family="Georgia, serif" font-size="16" font-weight="700" fill="#FFF8EE">I</text>

          <rect x="100" y="68" width="22" height="54" rx="4" fill="#E2A246" stroke="#3E2F25" stroke-width="1.6" />
          <rect x="105" y="76" width="12" height="2.5" rx="1" fill="#FFF4DC" />

          <!-- Dashed empty slot in the middle -->
          <rect
            x="134"
            y="58"
            width="36"
            height="64"
            rx="5"
            fill="#FFF8EC"
            fill-opacity="0.72"
            stroke="#C95F38"
            stroke-width="2"
            stroke-dasharray="5 4"
          />

          <!-- Floating tilted book dropping into the gap -->
          <g transform="translate(152 34) rotate(-9)">
            <rect x="-15" y="-22" width="30" height="44" rx="4" fill="#4B7E87" stroke="#3E2F25" stroke-width="1.6" />
            <rect x="-10" y="-15" width="20" height="3" rx="1.5" fill="#DCECEE" />
            <rect x="-10" y="12" width="20" height="3" rx="1.5" fill="#DCECEE" />
            <circle cx="0" cy="-1" r="5" fill="#F6C86E" />
          </g>

          <!-- Dotted arc guiding book into slot -->
          <path
            d="M178 36 C198 44, 196 66, 174 78"
            fill="none"
            stroke="#B84E29"
            stroke-width="1.8"
            stroke-dasharray="3.5 3.5"
            stroke-linecap="round"
          />
          <path d="M177 72 L171 79 L180 81" fill="none" stroke="#B84E29" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />

          <!-- Right books + Anchor Omega -->
          <rect x="198" y="64" width="24" height="58" rx="4" fill="#9C5663" stroke="#3E2F25" stroke-width="1.6" />
          <rect x="203" y="74" width="14" height="2.5" rx="1" fill="#F6DFE3" />

          <rect x="224" y="54" width="28" height="68" rx="4" fill="#D4844A" stroke="#3E2F25" stroke-width="1.6" />
          <rect x="229" y="61" width="18" height="10" rx="3" fill="#F6C86E" stroke="#3E2F25" stroke-width="1.2" />
          <text x="238" y="102" text-anchor="middle" font-family="Georgia, serif" font-size="15" font-weight="700" fill="#FFF8EE">&#937;</text>

          <rect x="254" y="70" width="20" height="52" rx="4" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.6" />

          <!-- Warm sparkles -->
          <path d="M122 30l2 5 5 2-5 2-2 5-2-5-5-2 5-2z" fill="#E2A246" />
          <circle cx="204" cy="30" r="2.5" fill="#C95F38" opacity="0.7" />
        </g>

        <!-- 2. Odd One Out: three parchment cards, two linked sage leaves, one coral odd card + magnifier -->
        <g v-else-if="variant === 'odd-one-out'">
          <!-- Connecting golden dotted arc between matching left cards -->
          <path
            d="M84 118 Q121 136 158 118"
            fill="none"
            stroke="#D69538"
            stroke-width="2"
            stroke-dasharray="4 4"
            stroke-linecap="round"
          />

          <!-- Card 1 (sage olive leaf) -->
          <g transform="translate(52 34)">
            <rect x="0" y="0" width="64" height="78" rx="12" fill="#FFFDF9" stroke="#3E2F25" stroke-width="1.6" />
            <circle cx="32" cy="34" r="18" fill="#E6F1E7" />
            <path d="M23 43 C23 29, 34 21, 42 23 C41 35, 34 43, 23 43 Z" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.4" />
            <path d="M23 43 Q31 35 39 26" fill="none" stroke="#FFFDF9" stroke-width="1.4" stroke-linecap="round" />
            <rect x="16" y="60" width="32" height="5" rx="2.5" fill="#C7D9C9" />
          </g>

          <!-- Card 2 (matching sage olive leaf) -->
          <g transform="translate(126 34)">
            <rect x="0" y="0" width="64" height="78" rx="12" fill="#FFFDF9" stroke="#3E2F25" stroke-width="1.6" />
            <circle cx="32" cy="34" r="18" fill="#E6F1E7" />
            <path d="M23 43 C23 29, 34 21, 42 23 C41 35, 34 43, 23 43 Z" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.4" />
            <path d="M23 43 Q31 35 39 26" fill="none" stroke="#FFFDF9" stroke-width="1.4" stroke-linecap="round" />
            <rect x="16" y="60" width="32" height="5" rx="2.5" fill="#C7D9C9" />
          </g>

          <!-- Card 3 (popped terracotta odd card) -->
          <g transform="translate(204 22) rotate(5)">
            <rect x="0" y="0" width="66" height="80" rx="12" fill="#FCECE6" stroke="#B84E29" stroke-width="2" />
            <circle cx="33" cy="35" r="18" fill="#F6D0C1" />
            <path d="M33 21l4 9 9 1-7 6 2 9-8-5-8 5 2-9-7-6 9-1z" fill="#C95F38" stroke="#3E2F25" stroke-width="1.3" stroke-linejoin="round" />
            <rect x="17" y="62" width="32" height="5" rx="2.5" fill="#E0A58F" />
          </g>

          <!-- Brass magnifying glass inspecting the odd card -->
          <g transform="translate(248 76)">
            <line x1="15" y1="15" x2="32" y2="32" stroke="#6E472B" stroke-width="6" stroke-linecap="round" />
            <line x1="15" y1="15" x2="32" y2="32" stroke="#D89B48" stroke-width="3" stroke-linecap="round" />
            <circle cx="0" cy="0" r="20" fill="#FFFDF9" fill-opacity="0.45" stroke="#C88A36" stroke-width="4" />
            <circle cx="0" cy="0" r="20" fill="none" stroke="#3E2F25" stroke-width="1.3" />
            <path d="M-10 -8 A12 12 0 0 1 6 -12" fill="none" stroke="#FFFFFF" stroke-width="2.2" stroke-linecap="round" />
          </g>

          <!-- Sparkle -->
          <path d="M278 24l2 5 5 2-5 2-2 5-2-5-5-2 5-2z" fill="#E2A246" />
        </g>

        <!-- 3. True Name: unrolled parchment scroll with name banner + check & cross wax seals -->
        <g v-else-if="variant === 'true-name'">
          <!-- Scroll body -->
          <rect x="86" y="24" width="148" height="104" rx="10" fill="#FFF8E8" stroke="#3E2F25" stroke-width="1.7" />
          <!-- Top & bottom wooden scroll spindles -->
          <rect x="74" y="18" width="172" height="14" rx="7" fill="#D49A5A" stroke="#3E2F25" stroke-width="1.6" />
          <rect x="74" y="120" width="172" height="14" rx="7" fill="#D49A5A" stroke="#3E2F25" stroke-width="1.6" />
          <circle cx="74" cy="25" r="5" fill="#A86E38" stroke="#3E2F25" stroke-width="1.3" />
          <circle cx="246" cy="25" r="5" fill="#A86E38" stroke="#3E2F25" stroke-width="1.3" />
          <circle cx="74" cy="127" r="5" fill="#A86E38" stroke="#3E2F25" stroke-width="1.3" />
          <circle cx="246" cy="127" r="5" fill="#A86E38" stroke="#3E2F25" stroke-width="1.3" />

          <!-- Scroll calligraphic lines & highlighted name pill -->
          <rect x="108" y="45" width="104" height="5" rx="2.5" fill="#D9C3A3" />
          <rect x="102" y="59" width="116" height="24" rx="8" fill="#FBE5BA" stroke="#C98A3A" stroke-width="1.4" />
          <rect x="116" y="68" width="88" height="6" rx="3" fill="#8C5828" opacity="0.72" />
          <rect x="114" y="93" width="92" height="5" rx="2.5" fill="#D9C3A3" />
          <rect x="126" y="104" width="68" height="5" rx="2.5" fill="#E4D2B7" />

          <!-- Left Sage Wax Seal (Checkmark) -->
          <g transform="translate(46 76)">
            <circle cx="0" cy="0" r="22" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.6" />
            <circle cx="0" cy="0" r="16" fill="none" stroke="#DCEBD9" stroke-width="1.4" stroke-dasharray="3 2" />
            <path d="M-7 0 L-2 5 L8 -6" fill="none" stroke="#FFFDF9" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" />
          </g>

          <!-- Right Terracotta Wax Seal (Cross) -->
          <g transform="translate(274 76)">
            <circle cx="0" cy="0" r="22" fill="#C95F38" stroke="#3E2F25" stroke-width="1.6" />
            <circle cx="0" cy="0" r="16" fill="none" stroke="#FADCD0" stroke-width="1.4" stroke-dasharray="3 2" />
            <path d="M-6 -6 L6 6 M6 -6 L-6 6" fill="none" stroke="#FFFDF9" stroke-width="3" stroke-linecap="round" />
          </g>

          <path d="M44 30l2 4 4 2-4 2-2 4-2-4-4-2 4-2z" fill="#E2A246" />
        </g>

        <!-- 4. Continue the Verse: open book, bookmark ribbon, golden blank slot + quill pen -->
        <g v-else-if="variant === 'continue-verse'" transform="translate(0 -5)">
          <!-- Book cover base -->
          <rect x="44" y="34" width="224" height="94" rx="10" fill="#8F5338" stroke="#3E2F25" stroke-width="1.7" />
          <!-- Left page -->
          <path d="M52 30 H154 V120 H52 C48 120 46 118 46 114 V36 C46 32 48 30 52 30 Z" fill="#FFFDF7" stroke="#3E2F25" stroke-width="1.4" />
          <!-- Right page -->
          <path d="M158 30 H260 C264 30 266 32 266 36 V114 C266 118 264 120 260 120 H158 V30 Z" fill="#FFF9ED" stroke="#3E2F25" stroke-width="1.4" />
          <!-- Spine shadow & bookmark ribbon -->
          <line x1="156" y1="30" x2="156" y2="122" stroke="#D8C3A5" stroke-width="2.5" />
          <path d="M151 118 L151 140 L156 135 L161 140 L161 118 Z" fill="#C95F38" stroke="#3E2F25" stroke-width="1.2" />

          <!-- Left page verse lines -->
          <rect x="64" y="46" width="66" height="5" rx="2.5" fill="#C9B397" />
          <rect x="64" y="58" width="74" height="5" rx="2.5" fill="#D8C6AE" />
          <rect x="64" y="70" width="58" height="5" rx="2.5" fill="#D8C6AE" />
          <rect x="64" y="86" width="72" height="5" rx="2.5" fill="#C9B397" />
          <rect x="64" y="98" width="52" height="5" rx="2.5" fill="#D8C6AE" />

          <!-- Right page: start of verse + highlighted blank slot -->
          <rect x="172" y="46" width="68" height="5" rx="2.5" fill="#C9B397" />
          <rect x="172" y="58" width="44" height="5" rx="2.5" fill="#D8C6AE" />
          <rect x="172" y="72" width="78" height="20" rx="6" fill="#FBE6BC" stroke="#D99B38" stroke-width="1.6" stroke-dasharray="4 3" />
          <line x1="184" y1="82" x2="238" y2="82" stroke="#B84E29" stroke-width="2" stroke-dasharray="6 4" stroke-linecap="round" />
          <rect x="172" y="102" width="60" height="5" rx="2.5" fill="#D8C6AE" />

          <!-- Feather quill pen writing into the blank -->
          <g transform="translate(244 64) rotate(28)">
            <path d="M0 0 C-8 -22, 4 -44, 18 -54 C20 -34, 14 -14, 4 0 Z" fill="#E2A246" stroke="#3E2F25" stroke-width="1.5" />
            <path d="M0 0 L4 14 L8 2" fill="#FFFDF9" stroke="#3E2F25" stroke-width="1.3" />
            <line x1="3" y1="-2" x2="14" y2="-44" stroke="#FFF8E8" stroke-width="1.4" stroke-linecap="round" />
          </g>

          <!-- Decorative quote marks & sparkle -->
          <text x="28" y="46" font-family="Georgia, serif" font-size="24" font-weight="700" fill="#C95F38" opacity="0.55">&#171;</text>
          <path d="M284 36l2 4 4 2-4 2-2 4-2-4-4-2 4-2z" fill="#E2A246" />
        </g>

        <!-- 4b. Scripture Slip: parchment verse scroll with one subtly highlighted word + golden magnifier -->
        <g v-else-if="variant === 'scripture-slip'">
          <rect x="46" y="24" width="212" height="104" rx="14" fill="#FFFDF7" stroke="#3E2F25" stroke-width="1.7" />
          <rect x="64" y="40" width="84" height="7" rx="3.5" fill="#C9B397" />
          <rect x="64" y="56" width="52" height="7" rx="3.5" fill="#D8C6AE" />
          <rect x="122" y="52" width="66" height="16" rx="6" fill="#FCE2D6" stroke="#B84E29" stroke-width="1.6" />
          <rect x="130" y="57.5" width="50" height="5" rx="2.5" fill="#B84E29" />
          <rect x="194" y="56" width="44" height="7" rx="3.5" fill="#D8C6AE" />
          <rect x="64" y="76" width="160" height="7" rx="3.5" fill="#D8C6AE" />
          <rect x="64" y="92" width="118" height="7" rx="3.5" fill="#C9B397" />
          <g transform="translate(248 82)">
            <line x1="14" y1="14" x2="28" y2="28" stroke="#6E472B" stroke-width="5.5" stroke-linecap="round" />
            <circle cx="0" cy="0" r="18" fill="#FFFDF9" fill-opacity="0.5" stroke="#D89B48" stroke-width="3.8" />
            <circle cx="0" cy="0" r="18" fill="none" stroke="#3E2F25" stroke-width="1.3" />
          </g>
          <path d="M276 28l2 4 4 2-4 2-2 4-2-4-4-2 4-2z" fill="#E2A246" />
        </g>

        <!-- 5. Wrong Pictures: two side-by-side framed landscapes with a highlighted anomaly + magnifier -->
        <g v-else-if="variant === 'wrong-pictures'">
          <!-- Left wooden frame -->
          <rect x="34" y="26" width="112" height="94" rx="10" fill="#C9925B" stroke="#3E2F25" stroke-width="1.6" />
          <rect x="42" y="34" width="96" height="78" rx="5" fill="#F6EBDC" />
          <!-- Left landscape: sun, hills, cottage -->
          <circle cx="62" cy="52" r="9" fill="#E2A246" />
          <path d="M42 94 Q68 72 96 86 T138 82 V112 H42 Z" fill="#7CA37F" />
          <rect x="96" y="76" width="22" height="18" fill="#FFFDF9" stroke="#3E2F25" stroke-width="1.3" />
          <path d="M93 76 L107 64 L121 76 Z" fill="#C95F38" stroke="#3E2F25" stroke-width="1.3" stroke-linejoin="round" />

          <!-- Right wooden frame -->
          <rect x="166" y="26" width="112" height="94" rx="10" fill="#C9925B" stroke="#3E2F25" stroke-width="1.6" />
          <rect x="174" y="34" width="96" height="78" rx="5" fill="#F6EBDC" />
          <!-- Right landscape: crescent instead of sun (the difference!) -->
          <path d="M198 44 A9 9 0 1 0 202 60 A7 7 0 1 1 198 44 Z" fill="#9C5663" />
          <path d="M174 94 Q200 72 228 86 T270 82 V112 H174 Z" fill="#7CA37F" />
          <rect x="228" y="76" width="22" height="18" fill="#FFFDF9" stroke="#3E2F25" stroke-width="1.3" />
          <path d="M225 76 L239 64 L253 76 Z" fill="#C95F38" stroke="#3E2F25" stroke-width="1.3" stroke-linejoin="round" />

          <!-- Dashed terracotta ring + magnifier over difference -->
          <circle cx="195" cy="52" r="17" fill="none" stroke="#B84E29" stroke-width="2" stroke-dasharray="4 3" />
          <g transform="translate(274 96)">
            <line x1="11" y1="11" x2="24" y2="24" stroke="#6E472B" stroke-width="5" stroke-linecap="round" />
            <circle cx="0" cy="0" r="15" fill="#FFFDF9" fill-opacity="0.55" stroke="#D89B48" stroke-width="3.5" />
            <circle cx="0" cy="0" r="15" fill="none" stroke="#3E2F25" stroke-width="1.2" />
          </g>
        </g>

        <!-- 6. Geography (topic): folded parchment map, route, compass rose, pins -->
        <g v-else-if="variant === 'geography'">
          <!-- Folded 3-panel parchment map -->
          <path d="M40 34 L118 24 L118 118 L40 128 Z" fill="#FFF7E6" stroke="#3E2F25" stroke-width="1.5" stroke-linejoin="round" />
          <path d="M118 24 L198 34 L198 128 L118 118 Z" fill="#F6E8CC" stroke="#3E2F25" stroke-width="1.5" stroke-linejoin="round" />
          <path d="M198 34 L276 24 L276 118 L198 128 Z" fill="#FFF7E6" stroke="#3E2F25" stroke-width="1.5" stroke-linejoin="round" />

          <!-- Soft terrain & river -->
          <path d="M54 96 Q84 68 110 88 T170 84 T244 74" fill="none" stroke="#76A5AF" stroke-width="5" stroke-linecap="round" opacity="0.55" />
          <path d="M68 58 Q128 42 162 72 T236 58" fill="none" stroke="#B84E29" stroke-width="2" stroke-dasharray="5 4" stroke-linecap="round" />

          <!-- Location pins -->
          <g transform="translate(68 54)">
            <path d="M0 0 C-7 -9 -7 -18 0 -18 C7 -18 7 -9 0 0 Z" fill="#C95F38" stroke="#3E2F25" stroke-width="1.3" />
            <circle cx="0" cy="-12" r="2.5" fill="#FFFDF9" />
          </g>
          <g transform="translate(236 56)">
            <path d="M0 0 C-7 -9 -7 -18 0 -18 C7 -18 7 -9 0 0 Z" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.3" />
            <circle cx="0" cy="-12" r="2.5" fill="#FFFDF9" />
          </g>

          <!-- Compass rose -->
          <g transform="translate(248 102)">
            <circle cx="0" cy="0" r="22" fill="#FFFDF9" stroke="#3E2F25" stroke-width="1.5" />
            <path d="M0 -16 L5 0 L0 16 L-5 0 Z" fill="#C95F38" />
            <path d="M-16 0 L0 -5 L16 0 L0 5 Z" fill="#E2A246" />
            <circle cx="0" cy="0" r="3" fill="#3E2F25" />
          </g>
        </g>

        <!-- 7. History (topic): classical arch, golden hourglass, rolled chronicle -->
        <g v-else-if="variant === 'history'" transform="translate(0 4)">
          <!-- Classical stone arch & columns -->
          <path d="M70 124 V66 A46 46 0 0 1 162 66 V124" fill="none" stroke="#D9C2A3" stroke-width="14" />
          <path d="M70 124 V66 A46 46 0 0 1 162 66 V124" fill="none" stroke="#3E2F25" stroke-width="1.5" />
          <rect x="52" y="120" width="128" height="10" rx="4" fill="#C2A37D" stroke="#3E2F25" stroke-width="1.4" />

          <!-- Golden Hourglass -->
          <g transform="translate(116 82)">
            <rect x="-18" y="-28" width="36" height="6" rx="3" fill="#8C5828" stroke="#3E2F25" stroke-width="1.3" />
            <rect x="-18" y="22" width="36" height="6" rx="3" fill="#8C5828" stroke="#3E2F25" stroke-width="1.3" />
            <path d="M-13 -22 H13 L2 0 L13 22 H-13 L-2 0 Z" fill="#FFF8E8" stroke="#3E2F25" stroke-width="1.4" stroke-linejoin="round" />
            <path d="M-8 20 L0 8 L8 20 Z" fill="#E2A246" />
          </g>

          <!-- Chronicle scroll on the right -->
          <g transform="translate(216 58)">
            <rect x="0" y="0" width="54" height="68" rx="6" fill="#FFF7E6" stroke="#3E2F25" stroke-width="1.5" />
            <rect x="-6" y="-4" width="66" height="10" rx="5" fill="#D49A5A" stroke="#3E2F25" stroke-width="1.4" />
            <rect x="10" y="18" width="34" height="4" rx="2" fill="#C9B397" />
            <rect x="10" y="28" width="28" height="4" rx="2" fill="#D8C6AE" />
            <rect x="10" y="38" width="32" height="4" rx="2" fill="#D8C6AE" />
            <circle cx="38" cy="54" r="6" fill="#C95F38" />
          </g>
        </g>

        <!-- 8. Nature (topic): sunlit rolling hills, botanical olive branch, sun & birds -->
        <g v-else-if="variant === 'nature'">
          <circle cx="242" cy="44" r="20" fill="#F2B84B" />
          <circle cx="242" cy="44" r="28" fill="#F2B84B" opacity="0.24" />
          <!-- Distant hills -->
          <path d="M-320 96 Q-240 68 -156 96 T0 108 Q80 68 164 96 T320 84 Q400 72 484 96 T640 84 V160 H-320 Z" fill="#B6CEAF" />
          <path d="M-320 118 Q-210 88 -110 118 T0 124 Q110 88 210 118 T320 106 Q430 88 530 118 T640 106 V160 H-320 Z" fill="#6F9A76" />
          <!-- Botanical branch -->
          <path d="M52 128 Q88 86 136 56" fill="none" stroke="#3E2F25" stroke-width="2.2" stroke-linecap="round" />
          <ellipse cx="82" cy="92" rx="12" ry="6" transform="rotate(-30 82 92)" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.3" />
          <ellipse cx="106" cy="82" rx="12" ry="6" transform="rotate(20 106 82)" fill="#7CA37F" stroke="#3E2F25" stroke-width="1.3" />
          <ellipse cx="118" cy="62" rx="11" ry="5.5" transform="rotate(-35 118 62)" fill="#5E8C68" stroke="#3E2F25" stroke-width="1.3" />
          <!-- Birds -->
          <path d="M180 42 Q186 36 192 42 Q198 36 204 42" fill="none" stroke="#5E4D40" stroke-width="1.8" stroke-linecap="round" />
          <path d="M156 56 Q160 51 165 56 Q170 51 174 56" fill="none" stroke="#5E4D40" stroke-width="1.5" stroke-linecap="round" />
        </g>

        <!-- 9. Music (topic): warm wooden lyre/harp with curved staff & notes -->
        <g v-else-if="variant === 'music'">
          <!-- Curved staff lines -->
          <path d="M24 96 Q160 54 296 92" fill="none" stroke="#D7C0A0" stroke-width="1.5" />
          <path d="M24 106 Q160 64 296 102" fill="none" stroke="#D7C0A0" stroke-width="1.5" />
          <path d="M24 116 Q160 74 296 112" fill="none" stroke="#D7C0A0" stroke-width="1.5" />

          <!-- Wooden Lyre -->
          <g transform="translate(160 78)">
            <path d="M-24 28 C-34 2, -26 -34, -12 -38 C-4 -40, -6 -24, -12 -18 C-16 -12, -16 14, -12 24 H12 C16 14, 16 -12, 12 -18 C6 -24, 4 -40, 12 -38 C26 -34, 34 2, 24 28 Z" fill="#D4844A" stroke="#3E2F25" stroke-width="1.6" />
            <rect x="-18" y="-32" width="36" height="6" rx="3" fill="#B84E29" stroke="#3E2F25" stroke-width="1.4" />
            <line x1="-8" y1="-26" x2="-8" y2="24" stroke="#FFF4DC" stroke-width="1.3" />
            <line x1="0" y1="-26" x2="0" y2="24" stroke="#FFF4DC" stroke-width="1.3" />
            <line x1="8" y1="-26" x2="8" y2="24" stroke="#FFF4DC" stroke-width="1.3" />
          </g>

          <!-- Musical notes -->
          <g fill="#B84E29" stroke="#3E2F25" stroke-width="1.2">
            <circle cx="78" cy="84" r="6" />
            <path d="M84 84 V56 L100 52 V78" fill="none" stroke="#3E2F25" stroke-width="2" stroke-linecap="round" />
            <circle cx="94" cy="79" r="6" />
          </g>
          <g fill="#5E8C68" stroke="#3E2F25" stroke-width="1.2">
            <circle cx="242" cy="70" r="6" />
            <path d="M248 70 V44 L260 48" fill="none" stroke="#3E2F25" stroke-width="2" stroke-linecap="round" />
          </g>
        </g>

        <!-- 10. Scripture (topic): open illuminated book + warm lantern glow -->
        <g v-else-if="variant === 'scripture'">
          <!-- Radiating warm sunbeams -->
          <path d="M160 66 L108 16 M160 66 L160 12 M160 66 L212 16" stroke="#E2A246" stroke-width="3" stroke-linecap="round" opacity="0.45" />
          <!-- Open Book -->
          <rect x="54" y="48" width="212" height="76" rx="8" fill="#9E5B3B" stroke="#3E2F25" stroke-width="1.6" />
          <path d="M62 42 H158 V116 H62 Z" fill="#FFFDF7" stroke="#3E2F25" stroke-width="1.4" />
          <path d="M162 42 H258 V116 H162 Z" fill="#FFF8EA" stroke="#3E2F25" stroke-width="1.4" />
          <rect x="76" y="58" width="66" height="5" rx="2.5" fill="#C9B397" />
          <rect x="76" y="70" width="60" height="5" rx="2.5" fill="#D8C6AE" />
          <rect x="76" y="82" width="54" height="5" rx="2.5" fill="#D8C6AE" />
          <rect x="176" y="58" width="66" height="5" rx="2.5" fill="#C9B397" />
          <rect x="176" y="70" width="56" height="5" rx="2.5" fill="#D8C6AE" />
          <rect x="176" y="82" width="62" height="5" rx="2.5" fill="#D8C6AE" />
          <!-- Bookmark -->
          <path d="M155 116 V136 L160 131 L165 136 V116 Z" fill="#C95F38" stroke="#3E2F25" stroke-width="1.2" />
          <!-- Olive sprig -->
          <path d="M244 102 Q268 82 288 64" fill="none" stroke="#5E8C68" stroke-width="2" stroke-linecap="round" />
          <ellipse cx="268" cy="76" rx="8" ry="4" transform="rotate(-25 268 76)" fill="#5E8C68" />
        </g>

        <!-- 11. Default Quiz: fanned question card + tactile answer tiles with sage checkmark -->
        <g v-else>
          <!-- Back fanned card -->
          <g transform="translate(86 30) rotate(-8)">
            <rect x="0" y="0" width="68" height="86" rx="12" fill="#FBE5BA" stroke="#3E2F25" stroke-width="1.5" />
          </g>
          <!-- Front question card -->
          <g transform="translate(106 24)">
            <rect x="0" y="0" width="76" height="94" rx="14" fill="#FFFDF9" stroke="#3E2F25" stroke-width="1.7" />
            <circle cx="38" cy="40" r="22" :fill="`url(#${accentGradId})`" opacity="0.22" />
            <text x="38" y="51" text-anchor="middle" font-family="Georgia, serif" font-size="34" font-weight="700" fill="#B84E29">?</text>
            <rect x="18" y="72" width="40" height="5" rx="2.5" fill="#D9C3A3" />
          </g>

          <!-- Four tactile answer tiles on the right -->
          <g transform="translate(198 32)">
            <rect x="0" y="0" width="78" height="18" rx="6" fill="#FFFDF9" stroke="#C9B397" stroke-width="1.4" />
            <rect x="0" y="24" width="78" height="18" rx="6" fill="#EAF3EB" stroke="#5E8C68" stroke-width="1.8" />
            <path d="M10 33 L14 37 L21 29" fill="none" stroke="#265332" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" />
            <rect x="28" y="30" width="38" height="5" rx="2.5" fill="#5E8C68" opacity="0.6" />
            <rect x="0" y="48" width="78" height="18" rx="6" fill="#FFFDF9" stroke="#C9B397" stroke-width="1.4" />
            <rect x="0" y="72" width="78" height="18" rx="6" fill="#FFFDF9" stroke="#C9B397" stroke-width="1.4" />
          </g>

          <path d="M54 44l2 5 5 2-5 2-2 5-2-5-5-2 5-2z" fill="#E2A246" />
          <circle cx="288" cy="24" r="3" fill="#C95F38" opacity="0.65" />
        </g>
      </g>
    </svg>
  </div>
</template>

<script setup>
import { computed, useId } from 'vue'

const props = defineProps({
  variant: {
    type: String,
    required: true
  },
  seed: {
    type: String,
    default: ''
  }
})

const uid = useId()
const accentGradId = `solo-art-acc-${uid}`

const VARIANT_PALETTES = {
  'bible-order': {
    bgStart: '#FDF0DB',
    bgEnd: '#F5DDB9',
    orbPrimary: '#E8B874',
    orbSecondary: '#E49B78',
    accentTop: '#D16840',
    accentBottom: '#B84E29'
  },
  'odd-one-out': {
    bgStart: '#FBF2E2',
    bgEnd: '#F0DEC0',
    orbPrimary: '#9EC2A3',
    orbSecondary: '#E6A285',
    accentTop: '#5E8C68',
    accentBottom: '#436B4C'
  },
  'true-name': {
    bgStart: '#F9EEDB',
    bgEnd: '#EED9B7',
    orbPrimary: '#E2A246',
    orbSecondary: '#9EC2A3',
    accentTop: '#C98A3A',
    accentBottom: '#9E6622'
  },
  'continue-verse': {
    bgStart: '#FCF1E3',
    bgEnd: '#F2DCC2',
    orbPrimary: '#E49E7B',
    orbSecondary: '#E8BE78',
    accentTop: '#C95F38',
    accentBottom: '#9F4221'
  },
  'scripture-slip': {
    bgStart: '#FCF3E3',
    bgEnd: '#F3DEC3',
    orbPrimary: '#E49E7B',
    orbSecondary: '#9EC2A3',
    accentTop: '#B84E29',
    accentBottom: '#8C381B'
  },
  'wrong-pictures': {
    bgStart: '#FBECE6',
    bgEnd: '#F3D6CA',
    orbPrimary: '#E59F85',
    orbSecondary: '#E8C587',
    accentTop: '#C95F38',
    accentBottom: '#9F4221'
  },
  geography: {
    bgStart: '#EEF4F1',
    bgEnd: '#DAE8E2',
    orbPrimary: '#94BAC1',
    orbSecondary: '#E6BD80',
    accentTop: '#4B7E87',
    accentBottom: '#355D64'
  },
  history: {
    bgStart: '#F7EFE2',
    bgEnd: '#EAD9C0',
    orbPrimary: '#D9A76A',
    orbSecondary: '#C89B84',
    accentTop: '#A86E38',
    accentBottom: '#7E4F24'
  },
  nature: {
    bgStart: '#EFF5EC',
    bgEnd: '#DCE8D6',
    orbPrimary: '#F2C36B',
    orbSecondary: '#8EB594',
    accentTop: '#5E8C68',
    accentBottom: '#41694A'
  },
  music: {
    bgStart: '#FAF0E6',
    bgEnd: '#F1DCC8',
    orbPrimary: '#E2A58A',
    orbSecondary: '#E5C07B',
    accentTop: '#B84E29',
    accentBottom: '#8C381B'
  },
  scripture: {
    bgStart: '#FCF3E1',
    bgEnd: '#F3E0BC',
    orbPrimary: '#E8B866',
    orbSecondary: '#A8C6A7',
    accentTop: '#C98A3A',
    accentBottom: '#9E6622'
  }
}

const GENERIC_QUIZ_PALETTES = [
  {
    bgStart: '#FBF1E1',
    bgEnd: '#F2DEC2',
    orbPrimary: '#E4AC6E',
    orbSecondary: '#94B8BD',
    accentTop: '#D16840',
    accentBottom: '#B84E29'
  },
  {
    bgStart: '#EEF4F5',
    bgEnd: '#DCE8EB',
    orbPrimary: '#8FBAC2',
    orbSecondary: '#E6BD84',
    accentTop: '#4B7E87',
    accentBottom: '#355D64'
  },
  {
    bgStart: '#F4F3EA',
    bgEnd: '#E5E3CE',
    orbPrimary: '#A3BE9C',
    orbSecondary: '#E3B478',
    accentTop: '#5E8C68',
    accentBottom: '#42684B'
  }
]

function hashSeed(str) {
  let hash = 0
  for (let i = 0; i < str.length; i += 1) {
    hash = (hash * 31 + str.charCodeAt(i)) | 0
  }
  return Math.abs(hash)
}

const palette = computed(() => {
  if (VARIANT_PALETTES[props.variant]) {
    return VARIANT_PALETTES[props.variant]
  }
  const index = props.seed ? hashSeed(props.seed) % GENERIC_QUIZ_PALETTES.length : 0
  return GENERIC_QUIZ_PALETTES[index]
})

const artStyle = computed(() => ({
  '--art-bg-start': palette.value.bgStart,
  '--art-bg-end': palette.value.bgEnd,
  '--art-orb-primary': palette.value.orbPrimary,
  '--art-orb-secondary': palette.value.orbSecondary
}))
</script>

<style scoped>
.solo-illustration {
  position: relative;
  width: 100%;
  height: 140px;
  overflow: hidden;
  border-bottom: 1px solid var(--app-border);
  background: var(--app-art-sky);
}

.solo-illustration--odd-one-out { background: var(--app-art-lilac); }
.solo-illustration--true-name { background: var(--app-art-peach); }
.solo-illustration--continue-verse { background: var(--app-art-mint); }
.solo-illustration--scripture-slip { background: var(--app-art-indigo); }
.solo-illustration--wrong-pictures { background: var(--app-art-peach); }

.solo-illustration::before,
.solo-illustration::after {
  content: '';
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
}

.solo-illustration::before {
  width: 112px;
  height: 112px;
  top: -34px;
  right: -8px;
  background: var(--app-accent-soft);
  opacity: 0.45;
}

.solo-illustration::after {
  width: 96px;
  height: 96px;
  bottom: -32px;
  left: -4px;
  background: var(--app-violet-bg);
  opacity: 0.35;
}

.solo-illustration__svg {
  position: relative;
  z-index: 1;
  display: block;
  width: 100%;
  height: 100%;
  overflow: visible;
  transition: transform 0.35s ease;
}

@media (max-width: 640px) {
  .solo-illustration::before {
    width: 82px;
    height: 82px;
    top: -24px;
    right: -6px;
  }

  .solo-illustration::after {
    width: 72px;
    height: 72px;
    bottom: -24px;
    left: -4px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .solo-illustration__svg {
    transition: none;
  }
}
</style>
