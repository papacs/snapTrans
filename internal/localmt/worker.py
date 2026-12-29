"""Isolated, offline OPUS-MT preview. Only JSON lines go over private pipes."""
import json
import os
import sys

sys.path.insert(0, os.path.abspath("lib"))
import ctranslate2
import sentencepiece as sp


def load(pair):
    return (
        ctranslate2.Translator(pair, device="cpu", compute_type="int8",
                              inter_threads=1, intra_threads=3),
        sp.SentencePieceProcessor(model_file=pair + "/source.spm"),
        sp.SentencePieceProcessor(model_file=pair + "/target.spm"),
    )


models = {"to-zh": load("en-zh"), "to-en": load("zh-en")}


def translate(direction, lines):
    engine, source, target = models[direction]
    prefix = [">>cmn_Hans<<"] if direction == "to-zh" else []
    tokens = [prefix + source.encode(line, out_type=str) + ["</s>"] for line in lines]
    results = engine.translate_batch(tokens, beam_size=1, max_decoding_length=192)
    return [target.decode(result.hypotheses[0]).strip() for result in results]


def serve():
    for raw in sys.stdin.buffer:
        request = json.loads(raw)
        lines = request.get("lines")
        output = translate(request["direction"], lines) if lines else []
        print(json.dumps(output, ensure_ascii=True), flush=True)
        del request, raw, lines, output


serve()
