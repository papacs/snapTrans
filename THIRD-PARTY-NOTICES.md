# Third-Party Notices

The snapTrans Windows portable package includes
[RapidOCR-json v0.2.0](https://github.com/hiroi-sora/RapidOCR-json), distributed
under the MIT License.

## Optional Thai recognition data

Selecting Thai OCR downloads the PP-OCRv5 Thai mobile recognition model and
its matching dictionary directly from RapidAI on ModelScope. See the
[versioned model registry](https://github.com/RapidAI/RapidOCR/blob/v3.10.0/python/rapidocr/default_models.yaml)
and [RapidOCR model notices](https://github.com/RapidAI/RapidOCR/blob/main/python/MODEL_LICENSES.md).
The portable archive does not contain these optional files. For compatibility
with the bundled runtime, snapTrans changes the verified model copy's ONNX
IR declaration from 10 to 8 and adds the same CPU session settings used by
the stock model cache. The graph, opset, weights and dictionary are unchanged.

## RapidOCR-json

MIT License

Copyright (c) 2023 hiroi-sora

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
