using System;

namespace able.net {
    /**
     * What a function of the runtime may do to objects that its caller knows:
     * the translator keeps the storage of arrays across calls that say nothing
     * about them. Every public function, or its class, makes a statement; the
     * translator's test compares it with what the JVM's function does. Words:
     *
     *   none        touches no array of the program but to read it
     *   resizes N   may change size or storage of parameter N (an object is 0)
     *   stores N    may replace items of parameter N
     *   keeps N     may store parameter N somewhere, or return it
     *   fresh       the result is an object that nobody else knows
     *   calls       may run code of the program
     *   natural     the result is a number, and not negative
     *   waits       may wait for another task, or learn from one
     */
    [AttributeUsage(AttributeTargets.Class | AttributeTargets.Method | AttributeTargets.Constructor | AttributeTargets.Interface | AttributeTargets.Struct)]
    public sealed class EffectAttribute(string words) : Attribute {
        public readonly string words = words;
    }
}
