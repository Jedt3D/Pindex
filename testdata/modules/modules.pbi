; Module test file

DeclareModule StringUtils
  Declare.s Trim(input.s)
  Declare.i Length(input.s)
EndDeclareModule

Module StringUtils
  Procedure.s Trim(input.s)
    ProcedureReturn Trim(input)
  EndProcedure

  Procedure.i Length(input.s)
    ProcedureReturn Len(input)
  EndProcedure
EndModule

DeclareModule MathUtils
  #PI = 3.14159
  Declare.f CircleArea(radius.f)
EndDeclareModule

Module MathUtils
  Procedure.f CircleArea(radius.f)
    ProcedureReturn #PI * radius * radius
  EndProcedure
EndModule
