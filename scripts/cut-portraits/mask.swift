// Finds the person in each cell of a 5x5 portrait sheet and writes one grey mask.
// Usage: mask sheet.jpg out.png. Needs macOS 14 for its subject lifting.
import Vision
import CoreImage
import Foundation
let a = CommandLine.arguments
let ctx = CIContext()
let sheet = CIImage(contentsOf: URL(fileURLWithPath: a[1]))!
let n = 5, w = sheet.extent.width / CGFloat(n)
var out = CIImage(color: .black).cropped(to: sheet.extent)
for i in 0..<n { for j in 0..<n {
  let r = CGRect(x: CGFloat(i)*w, y: CGFloat(j)*w, width: w, height: w)
  let cell = sheet.cropped(to: r).transformed(by: CGAffineTransform(translationX: -r.minX, y: -r.minY)).transformed(by: CGAffineTransform(scaleX: 4, y: 4))
  let cg = ctx.createCGImage(cell, from: CGRect(x: 0, y: 0, width: w*4, height: w*4))!
  let h = VNImageRequestHandler(cgImage: cg)
  let fg = VNGenerateForegroundInstanceMaskRequest()
  try h.perform([fg])
  guard let o = fg.results?.first else { print("no subject \(a[1]) column \(i) row \(n-1-j)"); continue }
  var m = CIImage(cvPixelBuffer: try o.generateScaledMaskForImage(forInstances: o.allInstances, from: h))
  m = m.transformed(by: CGAffineTransform(scaleX: w/m.extent.width, y: w/m.extent.height)).transformed(by: CGAffineTransform(translationX: r.minX, y: r.minY)).cropped(to: r)
  out = m.composited(over: out)
}}
try ctx.writePNGRepresentation(of: out, to: URL(fileURLWithPath: a[2]), format: .L8, colorSpace: CGColorSpace(name: CGColorSpace.linearGray)!)
