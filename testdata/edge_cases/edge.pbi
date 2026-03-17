; Edge case test file

; Case insensitive keywords
PROCEDURE.i UpperCaseProc(x.i)
  ProcedureReturn x * 2
ENDPROCEDURE

procedure.s lowerCaseProc(s.s)
  ProcedureReturn UCase(s)
endprocedure

; Colon multi-statement (should not confuse parser)
Global a.i : Global b.i : Global c.s

; CompilerIf - parse ALL branches
CompilerIf #PB_Compiler_OS = #PB_OS_Windows
  Procedure.i GetPlatformID()
    ProcedureReturn 1
  EndProcedure
CompilerElse
  Procedure.i GetPlatformID_Unix()
    ProcedureReturn 2
  EndProcedure
CompilerEndIf

; Module scope operator :: should not be split
; UseModule StringUtils::Trim

; Constant with hex value
#COLOR_RED = $FF0000
#COLOR_GREEN = $00FF00

; Structure with Extends
Structure ExtendedItem Extends ItemInfo
  Extra.s
EndStructure

; EnumerationBinary
EnumerationBinary Flags
  #FLAG_READ
  #FLAG_WRITE
  #FLAG_EXECUTE
EndEnumeration

; BOM would be at start of file (tested separately)
