// Original background music for the intro video, synthesized with Web Audio so
// every render is identical and free of third-party rights. 112.5 BPM in C major:
// bar 6 lands on the solution scene (12.8 s) and bar 23 resolves under the URL.
(() => {
  const DURATION = 53;
  const BEAT = 60 / 112.5;
  const BAR = BEAT * 4;

  const CHORDS = {
    C: { pad: [60, 64, 67, 74], arp: [72, 76, 79, 84], bass: 36 },
    G: { pad: [59, 62, 67, 74], arp: [71, 74, 79, 83], bass: 43 },
    Am: { pad: [57, 64, 69, 72], arp: [69, 72, 76, 81], bass: 45 },
    F: { pad: [57, 60, 65, 67], arp: [69, 72, 77, 79], bass: 41 },
  };
  const LOOP = ['C', 'G', 'Am', 'F'];
  // One chord per bar: intro, problem, main loop, build, ending.
  const SONG = ['C', 'C', 'Am', 'F', 'Am', 'F', ...LOOP, ...LOOP, ...LOOP, ...LOOP, 'G', 'C', 'C'];
  const MAIN_START = 6;
  const BUILD = 22;
  const END = 23;
  const ARP = [0, 1, 2, 3, 1, 2, 3, 2];

  const midi = (note) => 440 * 2 ** ((note - 69) / 12);
  const at = (bar, beat = 0) => bar * BAR + beat * BEAT;

  function random(seed) {
    return () => {
      seed = (seed + 0x6d2b79f5) | 0;
      let x = Math.imul(seed ^ (seed >>> 15), 1 | seed);
      x = (x + Math.imul(x ^ (x >>> 7), 61 | x)) ^ x;
      return ((x ^ (x >>> 14)) >>> 0) / 4294967296;
    };
  }

  function noiseBuffer(ctx, seconds, seed, decay = 0) {
    const next = random(seed);
    const buffer = ctx.createBuffer(2, Math.round(seconds * ctx.sampleRate), ctx.sampleRate);
    for (let ch = 0; ch < 2; ch++) {
      const data = buffer.getChannelData(ch);
      for (let i = 0; i < data.length; i++) {
        const fade = decay ? Math.exp(-i / ctx.sampleRate / decay) : 1;
        data[i] = (next() * 2 - 1) * fade;
      }
    }
    return buffer;
  }

  function normalize(buffer, peak) {
    let max = 0;
    for (let ch = 0; ch < buffer.numberOfChannels; ch++) {
      for (const v of buffer.getChannelData(ch)) max = Math.max(max, Math.abs(v));
    }
    if (max === 0) return buffer;
    for (let ch = 0; ch < buffer.numberOfChannels; ch++) {
      const data = buffer.getChannelData(ch);
      for (let i = 0; i < data.length; i++) data[i] *= peak / max;
    }
    return buffer;
  }

  async function render(sampleRate = 48000) {
    const ctx = new OfflineAudioContext(2, Math.round(DURATION * sampleRate), sampleRate);
    const noise = noiseBuffer(ctx, 4, 7);

    const master = ctx.createGain();
    master.gain.setValueAtTime(1, DURATION - 2.4);
    master.gain.linearRampToValueAtTime(0, DURATION - 0.1);
    const comp = ctx.createDynamicsCompressor();
    comp.threshold.value = -16;
    comp.knee.value = 12;
    comp.ratio.value = 3;
    master.connect(comp).connect(ctx.destination);

    const reverb = ctx.createConvolver();
    reverb.buffer = noiseBuffer(ctx, 2.8, 11, 0.6);
    const wet = ctx.createGain();
    wet.gain.value = 0.3;
    reverb.connect(wet).connect(master);

    const echo = ctx.createDelay(1);
    echo.delayTime.value = BEAT * 0.75;
    const feedback = ctx.createGain();
    feedback.gain.value = 0.3;
    const echoOut = ctx.createGain();
    echoOut.gain.value = 0.35;
    echo.connect(feedback).connect(echo);
    echo.connect(echoOut).connect(master);
    echoOut.connect(reverb);

    function out(node, send = 0) {
      node.connect(master);
      if (!send) return;
      const g = ctx.createGain();
      g.gain.value = send;
      node.connect(g).connect(reverb);
    }

    function envelope(param, t, attack, hold, release, peak) {
      param.setValueAtTime(0, t);
      param.linearRampToValueAtTime(peak, t + attack);
      param.setValueAtTime(peak, t + attack + hold);
      param.exponentialRampToValueAtTime(0.0001, t + attack + hold + release);
    }

    function osc(type, freq, t, end, dest) {
      const o = ctx.createOscillator();
      o.type = type;
      o.frequency.value = freq;
      o.connect(dest);
      o.start(t);
      o.stop(end);
      return o;
    }

    function pad(notes, t, length, cutoff, peak) {
      const filter = ctx.createBiquadFilter();
      filter.type = 'lowpass';
      filter.frequency.value = cutoff;
      const amp = ctx.createGain();
      envelope(amp.gain, t, 0.6, length - 0.6, 1.2, peak);
      filter.connect(amp);
      out(amp, 0.5);
      for (const note of notes) {
        for (const side of [-1, 1]) {
          const pan = ctx.createStereoPanner();
          pan.pan.value = side * 0.4;
          pan.connect(filter);
          osc('sawtooth', midi(note), t, t + length + 1.3, pan).detune.value = side * 8;
        }
      }
    }

    function pluck(note, t, peak, side) {
      const filter = ctx.createBiquadFilter();
      filter.type = 'lowpass';
      filter.frequency.setValueAtTime(3200, t);
      filter.frequency.exponentialRampToValueAtTime(700, t + 0.2);
      const amp = ctx.createGain();
      envelope(amp.gain, t, 0.005, 0, 0.35, peak);
      const pan = ctx.createStereoPanner();
      pan.pan.value = side * 0.35;
      osc('square', midi(note), t, t + 0.4, filter);
      filter.connect(amp).connect(pan);
      out(pan, 0.3);
      pan.connect(echo);
    }

    function bass(note, t, length, peak) {
      const filter = ctx.createBiquadFilter();
      filter.type = 'lowpass';
      filter.frequency.value = 420;
      const amp = ctx.createGain();
      envelope(amp.gain, t, 0.01, length * 0.5, length * 0.5, peak);
      osc('triangle', midi(note), t, t + length + 0.05, filter);
      osc('sine', midi(note), t, t + length + 0.05, filter);
      filter.connect(amp);
      out(amp);
    }

    function bell(note, t, peak) {
      const amp = ctx.createGain();
      envelope(amp.gain, t, 0.005, 0, 2.2, peak);
      osc('sine', midi(note), t, t + 2.3, amp);
      const overtone = ctx.createGain();
      overtone.gain.value = 0.25;
      overtone.connect(amp);
      osc('sine', midi(note) * 3, t, t + 2.3, overtone);
      out(amp, 0.6);
    }

    function kick(t, peak, decay = 0.35) {
      const amp = ctx.createGain();
      envelope(amp.gain, t, 0.002, 0.02, decay, peak);
      const o = osc('sine', 140, t, t + decay + 0.1, amp);
      o.frequency.setValueAtTime(140, t);
      o.frequency.exponentialRampToValueAtTime(42, t + 0.12);
      out(amp);
    }

    let offset = 0;
    function hit(t, type, freq, q, decay, peak, send = 0) {
      const src = ctx.createBufferSource();
      src.buffer = noise;
      const filter = ctx.createBiquadFilter();
      filter.type = type;
      filter.frequency.value = freq;
      filter.Q.value = q;
      const amp = ctx.createGain();
      envelope(amp.gain, t, 0.001, 0, decay, peak);
      src.connect(filter).connect(amp);
      out(amp, send);
      offset = (offset + 0.137) % 1.5;
      src.start(t, offset, decay + 0.05);
    }

    const hat = (t, peak) => hit(t, 'highpass', 7000, 0.7, 0.05, peak);
    const tick = (t, peak) => hit(t, 'bandpass', 3500, 4, 0.03, peak, 0.2);
    const clap = (t) => hit(t, 'bandpass', 1600, 1, 0.18, 0.22, 0.4);

    function riser(from, to, peak) {
      const src = ctx.createBufferSource();
      src.buffer = noise;
      src.loop = true;
      const filter = ctx.createBiquadFilter();
      filter.type = 'bandpass';
      filter.Q.value = 3;
      filter.frequency.setValueAtTime(300, from);
      filter.frequency.exponentialRampToValueAtTime(6000, to);
      const amp = ctx.createGain();
      amp.gain.setValueAtTime(0, from);
      amp.gain.linearRampToValueAtTime(peak, to);
      amp.gain.linearRampToValueAtTime(0, to + 0.05);
      src.connect(filter).connect(amp);
      out(amp, 0.5);
      src.start(from);
      src.stop(to + 0.1);
    }

    function impact(t) {
      kick(t, 0.8, 1.2);
      hit(t, 'lowpass', 2000, 0.7, 1.5, 0.18, 0.8);
    }

    // Pads: repeated chords become one long note.
    for (let bar = 0; bar < SONG.length; ) {
      let length = 1;
      while (SONG[bar + length] === SONG[bar]) length++;
      const cutoff = bar < 2 ? 1100 : bar < MAIN_START ? 650 : bar < END ? 1700 : 1300;
      pad(CHORDS[SONG[bar]].pad, at(bar), length * BAR, cutoff, bar < MAIN_START ? 0.07 : 0.045);
      bar += length;
    }

    // Intro: a short bell motif under the logo.
    [[0, 1, 76], [0, 2, 79], [0, 3, 84], [1, 2, 83]].forEach(([bar, beat, note]) => bell(note, at(bar, beat), 0.08));

    // Problem: a quiet clock while the user waits for the browser.
    for (let bar = 2; bar < MAIN_START; bar++) {
      for (let beat = 0; beat < 4; beat++) tick(at(bar, beat), beat === 0 ? 0.12 : 0.07);
    }
    riser(at(5), at(MAIN_START), 0.12);

    // Main: drums, bass and arpeggio over the product scenes.
    impact(at(MAIN_START));
    for (let bar = MAIN_START; bar < BUILD; bar++) {
      const chord = CHORDS[SONG[bar]];
      for (let i = 0; i < 8; i++) {
        bass(chord.bass, at(bar, i / 2), BEAT / 2, i % 2 ? 0.16 : 0.22);
        pluck(chord.arp[ARP[i]], at(bar, i / 2), 0.05, i % 2 ? 1 : -1);
        if (i % 2) hat(at(bar, i / 2), 0.07);
        else if (bar >= 14) hat(at(bar, i / 2), 0.03);
      }
      kick(at(bar, 0), 0.6);
      kick(at(bar, 2), 0.6);
      if (bar >= 10) {
        clap(at(bar, 1));
        clap(at(bar, 3));
      }
    }

    // Build: one bar of rising sixteenths into the ending.
    const build = CHORDS[SONG[BUILD]];
    bass(build.bass, at(BUILD), BAR, 0.14);
    for (let i = 0; i < 16; i++) hat(at(BUILD, i / 4), 0.02 + i * 0.004);
    riser(at(BUILD), at(END), 0.1);

    // Ending: resolve on C under the URL and let it ring out.
    impact(at(END));
    bass(CHORDS.C.bass, at(END), BAR * 2, 0.14);
    [[0, 72], [1, 76], [2, 79], [3, 84]].forEach(([beat, note]) => bell(note, at(END, beat), 0.05));

    return normalize(await ctx.startRendering(), 0.6);
  }

  // A user-supplied track, trimmed to the video and faded out.
  async function fromFile(data, sampleRate = 48000) {
    const ctx = new OfflineAudioContext(2, Math.round(DURATION * sampleRate), sampleRate);
    const src = ctx.createBufferSource();
    src.buffer = await ctx.decodeAudioData(data);
    const fade = ctx.createGain();
    fade.gain.setValueAtTime(1, DURATION - 3);
    fade.gain.linearRampToValueAtTime(0, DURATION - 0.1);
    src.connect(fade).connect(ctx.destination);
    src.start(0);
    return ctx.startRendering();
  }

  window.TOA_MUSIC = { duration: DURATION, render, fromFile };
})();
