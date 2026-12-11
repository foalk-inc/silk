// The globals the server renderers of React and Solid use that QuickJS lacks,
// and the event loop the host drives. Run once in each VM, before any app
// code. A global the engine already has is left alone, except the timers,
// which always go through the host's loop.
(function (g) {
  "use strict";

  // console goes to the host's log. The host function takes the level and
  // the message.
  var log = g.__udoneLog;
  delete g.__udoneLog;
  var format = function (args) {
    var parts = [];
    for (var i = 0; i < args.length; i++) {
      var a = args[i];
      if (typeof a === "string") parts.push(a);
      else if (a instanceof Error) parts.push(a.stack ? a.name + ": " + a.message + "\n" + a.stack : String(a));
      else {
        try {
          parts.push(JSON.stringify(a) ?? String(a));
        } catch (e) {
          parts.push(String(a));
        }
      }
    }
    return parts.join(" ");
  };
  var logAt = function (level) {
    return function () { log(level, format(arguments)); };
  };
  g.console = {
    debug: logAt("debug"), log: logAt("info"), info: logAt("info"),
    warn: logAt("warn"), error: logAt("error"), trace: logAt("debug"),
  };

  if (typeof g.queueMicrotask !== "function") {
    g.queueMicrotask = function (f) { Promise.resolve().then(f); };
  }

  // Timers run in the order they are due, without waiting: a render does not
  // need real time to pass, and a build should not wait for it. Time stands
  // still for a timer's delay alone: Date.now() is the real clock.
  var timers = [], seq = 0, now = 0;
  g.setTimeout = function (fn, delay) {
    var args = Array.prototype.slice.call(arguments, 2);
    var id = ++seq;
    timers.push({ id: id, due: now + Math.max(0, Number(delay) || 0), fn: fn, args: args });
    return id;
  };
  g.clearTimeout = function (id) {
    for (var i = 0; i < timers.length; i++) {
      if (timers[i].id === id) {
        timers.splice(i, 1);
        return;
      }
    }
  };
  g.setInterval = function () {
    throw new Error("setInterval is not available while prerendering: a page that keeps running never finishes rendering");
  };
  g.clearInterval = function () {};
  // fire runs the timer due first, the earliest set first among equals, and
  // reports whether there was one.
  var fire = function () {
    if (timers.length === 0) return false;
    var next = 0;
    for (var i = 1; i < timers.length; i++) {
      if (timers[i].due < timers[next].due) next = i;
    }
    var t = timers.splice(next, 1)[0];
    now = t.due;
    if (typeof t.fn === "function") t.fn.apply(undefined, t.args);
    return true;
  };

  if (typeof g.performance === "undefined") {
    var origin = Date.now();
    g.performance = { timeOrigin: origin, now: function () { return Date.now() - origin; } };
  }

  // react-dom's server build schedules work with a MessageChannel; a message
  // is delivered as a timer.
  if (typeof g.MessageChannel !== "function") {
    var Port = function () { this.onmessage = null; this.other = null; };
    Port.prototype.postMessage = function (data) {
      var to = this.other;
      g.setTimeout(function () { if (typeof to.onmessage === "function") to.onmessage({ data: data }); }, 0);
    };
    Port.prototype.start = function () {};
    Port.prototype.close = function () {};
    g.MessageChannel = function MessageChannel() {
      this.port1 = new Port();
      this.port2 = new Port();
      this.port1.other = this.port2;
      this.port2.other = this.port1;
    };
  }

  if (typeof g.TextEncoder !== "function") {
    // encode writes s as UTF-8, a lone surrogate as U+FFFD, as the standard
    // says.
    var encode = function (s) {
      var out = [];
      for (var i = 0; i < s.length; i++) {
        var c = s.charCodeAt(i);
        if (c >= 0xd800 && c <= 0xdbff && i + 1 < s.length) {
          var d = s.charCodeAt(i + 1);
          if (d >= 0xdc00 && d <= 0xdfff) {
            c = 0x10000 + ((c - 0xd800) << 10) + (d - 0xdc00);
            i++;
          } else c = 0xfffd;
        } else if (c >= 0xd800 && c <= 0xdfff) c = 0xfffd;
        if (c < 0x80) out.push(c);
        else if (c < 0x800) out.push(0xc0 | (c >> 6), 0x80 | (c & 63));
        else if (c < 0x10000) out.push(0xe0 | (c >> 12), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
        else out.push(0xf0 | (c >> 18), 0x80 | ((c >> 12) & 63), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
      }
      return new Uint8Array(out);
    };
    g.TextEncoder = function TextEncoder() {};
    g.TextEncoder.prototype.encoding = "utf-8";
    g.TextEncoder.prototype.encode = function (s) {
      return encode(s === undefined ? "" : String(s));
    };
  }

  if (typeof g.TextDecoder !== "function") {
    g.TextDecoder = function TextDecoder() { this.pending = []; };
    g.TextDecoder.prototype.encoding = "utf-8";
    // decode reads UTF-8; with { stream: true } an incomplete sequence at the
    // end waits for the next call. An invalid byte becomes U+FFFD.
    g.TextDecoder.prototype.decode = function (input, options) {
      var bytes = this.pending.slice();
      if (input !== undefined) {
        var view = ArrayBuffer.isView(input)
          ? new Uint8Array(input.buffer, input.byteOffset, input.byteLength)
          : new Uint8Array(input);
        for (var k = 0; k < view.length; k++) bytes.push(view[k]);
      }
      var stream = Boolean(options && options.stream);
      var out = "", i = 0;
      while (i < bytes.length) {
        var c = bytes[i];
        var n = c < 0x80 ? 1 : c >= 0xc2 && c < 0xe0 ? 2 : c >= 0xe0 && c < 0xf0 ? 3 : c >= 0xf0 && c < 0xf5 ? 4 : 0;
        if (n === 0) {
          out += "�";
          i++;
          continue;
        }
        if (i + n > bytes.length) {
          if (stream) break;
          out += "�";
          i = bytes.length;
          break;
        }
        var cp = n === 1 ? c : c & (0xff >> (n + 1)), ok = true;
        for (var j = 1; j < n; j++) {
          var b = bytes[i + j];
          if ((b & 0xc0) !== 0x80) {
            ok = false;
            break;
          }
          cp = (cp << 6) | (b & 63);
        }
        if (!ok) {
          out += "�";
          i++;
          continue;
        }
        out += String.fromCodePoint(cp);
        i += n;
      }
      this.pending = stream ? bytes.slice(i) : [];
      return out;
    };
  }

  // Enough of ReadableStream for react-dom/static's prerender, which hands
  // back the page as a stream: a source with start, pull and cancel, its
  // controller, and a reader.
  if (typeof g.ReadableStream !== "function") {
    g.ReadableStream = function ReadableStream(source) {
      source = source || {};
      var queue = [], waiting = [], closed = false, failure = null, failed = false, pulling = false;
      var controller = {
        desiredSize: 1,
        enqueue: function (chunk) {
          if (waiting.length) waiting.shift().resolve({ value: chunk, done: false });
          else queue.push(chunk);
        },
        close: function () {
          closed = true;
          while (waiting.length) waiting.shift().resolve({ value: undefined, done: true });
        },
        error: function (e) {
          failed = true;
          failure = e;
          while (waiting.length) waiting.shift().reject(e);
        },
      };
      var pull = function () {
        if (pulling || closed || failed || typeof source.pull !== "function") return;
        pulling = true;
        Promise.resolve(source.pull(controller)).then(function () {
          pulling = false;
          if (waiting.length) pull();
        }, controller.error);
      };
      if (typeof source.start === "function") source.start(controller);
      this.getReader = function () {
        return {
          read: function () {
            if (queue.length) return Promise.resolve({ value: queue.shift(), done: false });
            if (failed) return Promise.reject(failure);
            if (closed) return Promise.resolve({ value: undefined, done: true });
            return new Promise(function (resolve, reject) {
              waiting.push({ resolve: resolve, reject: reject });
              pull();
            });
          },
          cancel: function (reason) {
            if (typeof source.cancel === "function") return Promise.resolve(source.cancel(reason));
            return Promise.resolve();
          },
          releaseLock: function () {},
        };
      };
    };
  }

  // The host's side of a call: start runs globalThis[name](arg) and records
  // how its promise settles; turn reports "done", or runs the next timer and
  // reports "more", or reports "idle" when nothing is left to run.
  var call = null;
  g.__udoneStart = function (name, arg) {
    var fn = g[name];
    if (typeof fn !== "function") throw new TypeError(name + " is not a function");
    var c = { done: false, failed: false, value: undefined, error: undefined };
    call = c;
    Promise.resolve().then(function () { return fn(arg); }).then(
      function (value) {
        c.done = true;
        c.value = value;
      },
      function (error) {
        c.done = true;
        c.failed = true;
        c.error = error;
      },
    );
  };
  g.__udoneTurn = function () {
    if (call.done) return "done";
    return fire() ? "more" : "idle";
  };
  g.__udoneResult = function () {
    var c = call;
    call = null;
    if (c.failed) throw c.error;
    if (typeof c.value !== "string") throw new TypeError("expected a string, got " + typeof c.value);
    return c.value;
  };
})(globalThis);
