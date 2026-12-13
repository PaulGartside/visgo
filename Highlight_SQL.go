
package main

import (
//"fmt"
)

type Highlight_SQL struct {
  p_fb  *FileBuf
  state HiStateFunc
}

func (m *Highlight_SQL) Init( p_fb *FileBuf ) {
  m.p_fb = p_fb
}

func (m *Highlight_SQL) Run_Range( st CrsPos, fn int ) {

  m.state = m.Hi_In_None

  l := st.crsLine
  p := st.crsChar

  for nil != m.state && l<fn {
    l,p = m.state( l, p )
  }
  m.Find_Styles_Keys_In_Range( st, fn )
}

func (m *Highlight_SQL) Find_Styles_Keys_In_Range( st CrsPos, fn int ) {

  Hi_FindKey_In_Range( m.p_fb, HiPairs_SQL[:], st, fn )
}

var HiPairs_SQL = [...]HiKeyVal {

  { "ABORT"            , HI_CONTROL },
  { "ACTION"           , HI_CONTROL },
  { "ADD"              , HI_CONTROL },
  { "AFTER"            , HI_CONTROL },
  { "ALL"              , HI_CONTROL },
  { "ALTER"            , HI_CONTROL },
  { "ALWAYS"           , HI_CONTROL },
  { "ANALYZE"          , HI_CONTROL },
  { "AND"              , HI_CONTROL },
  { "AS"               , HI_CONTROL },
  { "ASC"              , HI_CONTROL },
  { "ATTACH"           , HI_CONTROL },
  { "AUTOINCREMENT"    , HI_CONTROL },
  { "BEFORE"           , HI_CONTROL },
  { "BEGIN"            , HI_CONTROL },
  { "BETWEEN"          , HI_CONTROL },
  { "BY"               , HI_CONTROL },
  { "CASCADE"          , HI_CONTROL },
  { "CASE"             , HI_CONTROL },
  { "CAST"             , HI_CONTROL },
  { "CHECK"            , HI_CONTROL },
  { "COLLATE"          , HI_CONTROL },
  { "COLUMN"           , HI_CONTROL },
  { "COMMIT"           , HI_CONTROL },
  { "CONFLICT"         , HI_CONTROL },
  { "CONSTRAINT"       , HI_CONTROL },
  { "CREATE"           , HI_CONTROL },
  { "CROSS"            , HI_CONTROL },
  { "CURRENT"          , HI_CONTROL },
  { "CURRENT_DATE"     , HI_CONTROL },
  { "CURRENT_TIME"     , HI_CONTROL },
  { "CURRENT_TIMESTAMP", HI_CONTROL },
  { "DATABASE"         , HI_CONTROL },
  { "DEFAULT"          , HI_CONTROL },
  { "DEFERRABLE"       , HI_CONTROL },
  { "DEFERRED"         , HI_CONTROL },
  { "DELETE"           , HI_CONTROL },
  { "DESC"             , HI_CONTROL },
  { "DETACH"           , HI_CONTROL },
  { "DISTINCT"         , HI_CONTROL },
  { "DO"               , HI_CONTROL },
  { "DROP"             , HI_CONTROL },
  { "EACH"             , HI_CONTROL },
  { "ELSE"             , HI_CONTROL },
  { "END"              , HI_CONTROL },
  { "ESCAPE"           , HI_CONTROL },
  { "EXCEPT"           , HI_CONTROL },
  { "EXCLUDE"          , HI_CONTROL },
  { "EXCLUSIVE"        , HI_CONTROL },
  { "EXISTS"           , HI_CONTROL },
  { "EXPLAIN"          , HI_CONTROL },
  { "FAIL"             , HI_CONTROL },
  { "FILTER"           , HI_CONTROL },
  { "FIRST"            , HI_CONTROL },
  { "FOLLOWING"        , HI_CONTROL },
  { "FOR"              , HI_CONTROL },
  { "FOREIGN"          , HI_CONTROL },
  { "FROM"             , HI_CONTROL },
  { "FULL"             , HI_CONTROL },
  { "GENERATED"        , HI_CONTROL },
  { "GLOB"             , HI_CONTROL },
  { "GROUP"            , HI_CONTROL },
  { "GROUPS"           , HI_CONTROL },
  { "HAVING"           , HI_CONTROL },
  { "IF"               , HI_CONTROL },
  { "IGNORE"           , HI_CONTROL },
  { "IMMEDIATE"        , HI_CONTROL },
  { "IN"               , HI_CONTROL },
  { "INDEX"            , HI_CONTROL },
  { "INDEXED"          , HI_CONTROL },
  { "INITIALLY"        , HI_CONTROL },
  { "INNER"            , HI_CONTROL },
  { "INSERT"           , HI_CONTROL },
  { "INSTEAD"          , HI_CONTROL },
  { "INTERSECT"        , HI_CONTROL },
  { "INTO"             , HI_CONTROL },
  { "IS"               , HI_CONTROL },
  { "ISNULL"           , HI_CONTROL },
  { "JOIN"             , HI_CONTROL },
  { "KEY"              , HI_CONTROL },
  { "LAST"             , HI_CONTROL },
  { "LEFT"             , HI_CONTROL },
  { "LIKE"             , HI_CONTROL },
  { "LIMIT"            , HI_CONTROL },
  { "MATCH"            , HI_CONTROL },
  { "MATERIALIZED"     , HI_CONTROL },
  { "NATURAL"          , HI_CONTROL },
  { "NO"               , HI_CONTROL },
  { "NOT"              , HI_CONTROL },
  { "NOTHING"          , HI_CONTROL },
  { "NOTNULL"          , HI_CONTROL },
  { "NULL"             , HI_CONTROL },
  { "NULLS"            , HI_CONTROL },
  { "OF"               , HI_CONTROL },
  { "OFFSET"           , HI_CONTROL },
  { "ON"               , HI_CONTROL },
  { "OR"               , HI_CONTROL },
  { "ORDER"            , HI_CONTROL },
  { "OTHERS"           , HI_CONTROL },
  { "OUTER"            , HI_CONTROL },
  { "OVER"             , HI_CONTROL },
  { "PARTITION"        , HI_CONTROL },
  { "PLAN"             , HI_CONTROL },
  { "PRAGMA"           , HI_CONTROL },
  { "PRECEDING"        , HI_CONTROL },
  { "PRIMARY"          , HI_CONTROL },
  { "QUERY"            , HI_CONTROL },
  { "RAISE"            , HI_CONTROL },
  { "RANGE"            , HI_CONTROL },
  { "RECURSIVE"        , HI_CONTROL },
  { "REFERENCES"       , HI_CONTROL },
  { "REGEXP"           , HI_CONTROL },
  { "REINDEX"          , HI_CONTROL },
  { "RELEASE"          , HI_CONTROL },
  { "RENAME"           , HI_CONTROL },
  { "REPLACE"          , HI_CONTROL },
  { "RESTRICT"         , HI_CONTROL },
  { "RETURNING"        , HI_CONTROL },
  { "RIGHT"            , HI_CONTROL },
  { "ROLLBACK"         , HI_CONTROL },
  { "ROW"              , HI_CONTROL },
  { "ROWS"             , HI_CONTROL },
  { "SAVEPOINT"        , HI_CONTROL },
  { "SELECT"           , HI_CONTROL },
  { "SET"              , HI_CONTROL },
  { "TABLE"            , HI_CONTROL },
  { "TEMP"             , HI_CONTROL },
  { "TEMPORARY"        , HI_CONTROL },
  { "THEN"             , HI_CONTROL },
  { "TIES"             , HI_CONTROL },
  { "TO"               , HI_CONTROL },
  { "TRANSACTION"      , HI_CONTROL },
  { "TRIGGER"          , HI_CONTROL },
  { "UNBOUNDED"        , HI_CONTROL },
  { "UNION"            , HI_CONTROL },
  { "UNIQUE"           , HI_CONTROL },
  { "UPDATE"           , HI_CONTROL },
  { "USING"            , HI_CONTROL },
  { "VACUUM"           , HI_CONTROL },
  { "VALUES"           , HI_CONTROL },
  { "VIEW"             , HI_CONTROL },
  { "VIRTUAL"          , HI_CONTROL },
  { "WHEN"             , HI_CONTROL },
  { "WHERE"            , HI_CONTROL },
  { "WINDOW"           , HI_CONTROL },
  { "WITH"             , HI_CONTROL },
  { "WITHOUT"          , HI_CONTROL },

  { "NONE"      , HI_VARTYPE },
  { "REAL"      , HI_VARTYPE },
  { "BOOL"      , HI_VARTYPE },
  { "INTEGER"   , HI_VARTYPE },
  { "NUMERIC"   , HI_VARTYPE },
  { "TEXT"      , HI_VARTYPE },

  { "", 0 },
}


func (m *Highlight_SQL) Hi_In_None( l, p int ) (int,int) {
  m.state = nil
  for ; l<m.p_fb.NumLines(); l++ {
    LL := m.p_fb.LineLenB( l )

    for ; p<LL; p++ {
      m.p_fb.ClearSyntaxStyles( l, p )

      // c0 is ahead of c1 is ahead of c2: (c2,c1,c0)
      var c1 rune = 0; if( 0<p ) { c1 = rune(m.p_fb.GetB( l, p-1 )) }
      var c0 rune =                     rune(m.p_fb.GetB( l, p ))

      if       ( c1=='-' && c0=='-'  ) { m.state = m.Hi_Beg_Comment
      } else if(            c0=='\'' ) { m.state = m.Hi_In_SingleQuote
      } else if(            c0=='"'  ) { m.state = m.Hi_In_DoubleQuote
      } else if( !IsIdent( c1 ) && IsDigit(c0) ) { m.state = m.Hi_NumberBeg
      } else if( (c1==':' && c0==':') || (c1=='-' && c0=='>') ) {
        m.p_fb.SetSyntaxStyle( l, p-1, HI_VARTYPE )
        m.p_fb.SetSyntaxStyle( l, p  , HI_VARTYPE )

      } else if( (c1=='=' && c0=='=') ||
                 (c1=='&' && c0=='&') ||
                 (c1=='|' && c0=='|') ||
                 (c1=='|' && c0=='=') ||
                 (c1=='&' && c0=='=') ||
                 (c1=='!' && c0=='=') ||
                 (c1=='+' && c0=='=') ||
                 (c1=='-' && c0=='=') ) {
         m.p_fb.SetSyntaxStyle( l, p-1, HI_CONTROL )
         m.p_fb.SetSyntaxStyle( l, p  , HI_CONTROL )

      } else if( c0=='&' ||
                 c0=='.' ||
                 c0=='*' ||
                 c0=='[' ||
                 c0==']' ) {
        m.p_fb.SetSyntaxStyle( l, p, HI_VARTYPE );

      } else if( c0=='~' ||
                 c0=='=' || c0=='^' ||
                 c0==':' || c0=='%' ||
                 c0=='+' || c0=='-' ||
                 c0=='<' || c0=='>' ||
                 c0=='!' || c0=='?' ||
                 c0=='(' || c0==')' ||
                 c0=='{' || c0=='}' ||
                 c0==',' || c0==';' ||
                 c0=='/' || c0=='|' ) {
        m.p_fb.SetSyntaxStyle( l, p, HI_CONTROL )

      } else if( c0 < 32 || 126 < c0 ) {
        m.p_fb.SetSyntaxStyle( l, p, HI_NONASCII )
      }
      if( nil != m.state ) { return l,p }
    }
    p = 0
  }
  return l,p
}

func (m *Highlight_SQL) Hi_Beg_Comment( l, p int ) (int,int) {
  m.p_fb.SetSyntaxStyle( l, p-1, HI_COMMENT )
  m.p_fb.SetSyntaxStyle( l, p, HI_COMMENT )
  p++
  m.state = m.Hi_In__Comment
  return l,p
}

func (m *Highlight_SQL) Hi_In__Comment( l, p int ) (int,int) {
  var LL int = m.p_fb.LineLenB( l )
  for ; p<LL; p++ {
    m.p_fb.SetSyntaxStyle( l, p, HI_COMMENT )
  }
  p--
  m.state = m.Hi_End_Comment
  return l,p
}

func (m *Highlight_SQL) Hi_End_Comment( l, p int ) (int,int) {
  m.p_fb.SetSyntaxStyle( l, p, HI_COMMENT )
  p=0; l++
  m.state = m.Hi_In_None
  return l,p
}

// This shows one way to re-use class methods in Go:
//
func (m *Highlight_SQL) Hi_In_SingleQuote( l, p int ) (int,int) {

  l,p, m.state = Hi_In_SingleQuote_Base( l,p, m.p_fb, m.Hi_In_None, HI_CONST )

  return l,p
}

// This shows one way to re-use class methods in Go:
//
func (m *Highlight_SQL) Hi_In_DoubleQuote( l, p int ) (int,int) {

  l,p, m.state = Hi_In_DoubleQuote_Base( l,p, m.p_fb, m.Hi_In_None, HI_CONST )

  return l,p
}

func (m *Highlight_SQL) Hi_NumberBeg( l, p int ) (int,int) {

  l,p, m.state = Hi_NumberBeg_Base( l,p, m.p_fb, m.Hi_NumberIn, m.Hi_NumberHex )

  return l,p
}

func (m *Highlight_SQL) Hi_NumberIn( l, p int ) (int,int) {

  l,p, m.state = Hi_NumberIn_Base( l,p, m.p_fb, m.Hi_NumberIn,
                                                m.Hi_NumberFraction,
                                                m.Hi_NumberExponent,
                                                m.Hi_In_None )

  return l,p
}

func (m *Highlight_SQL) Hi_NumberHex( l, p int ) (int,int) {

  l,p, m.state = Hi_NumberHex_Base( l,p, m.p_fb, m.Hi_NumberHex,
                                                 m.Hi_In_None )

  return l,p
}

func (m *Highlight_SQL) Hi_NumberFraction( l, p int ) (int,int) {

  l,p, m.state = Hi_NumberFraction_Base( l,p, m.p_fb, m.Hi_NumberFraction,
                                                      m.Hi_NumberExponent,
                                                      m.Hi_In_None )

  return l,p
}

func (m *Highlight_SQL) Hi_NumberExponent( l, p int ) (int,int) {

  l,p, m.state = Hi_NumberExponent_Base( l,p, m.p_fb, m.Hi_NumberExponent,
                                                      m.Hi_In_None )

  return l,p
}

