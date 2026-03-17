; Utility functions

XIncludeFile "types.pbi"

Macro LogMessage(msg)
  PrintN("[LOG] " + msg)
EndMacro

Procedure.i ProcessItem(*item.ItemInfo)
  If *item = 0
    ProcedureReturn -1
  EndIf

  LogMessage("Processing: " + *item\Name)

  Select *item\Type
    Case #ITEM_FILE
      ProcedureReturn 1
    Case #ITEM_FOLDER
      ProcedureReturn 2
    Default
      ProcedureReturn 0
  EndSelect
EndProcedure

Procedure.s FormatSize(bytes.q)
  If bytes < 1024
    ProcedureReturn Str(bytes) + " B"
  ElseIf bytes < 1048576
    ProcedureReturn StrF(bytes / 1024.0, 1) + " KB"
  Else
    ProcedureReturn StrF(bytes / 1048576.0, 1) + " MB"
  EndIf
EndProcedure

Prototype.i CallbackProto(value.i)
