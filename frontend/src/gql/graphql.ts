/* eslint-disable */
import type { TypedDocumentNode as DocumentNode } from '@graphql-typed-document-node/core';
export type Maybe<T> = T | null;
export type InputMaybe<T> = Maybe<T>;
export type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
export type MakeOptional<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]?: Maybe<T[SubKey]> };
export type MakeMaybe<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]: Maybe<T[SubKey]> };
export type MakeEmpty<T extends { [key: string]: unknown }, K extends keyof T> = { [_ in K]?: never };
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
/** All built-in and custom scalars, mapped to their actual values */
export type Scalars = {
  ID: { input: string; output: string; }
  String: { input: string; output: string; }
  Boolean: { input: boolean; output: boolean; }
  Int: { input: number; output: number; }
  Float: { input: number; output: number; }
  numeric: { input: number | string; output: number | string; }
  smallint: { input: any; output: any; }
  timestamptz: { input: string; output: string; }
  uuid: { input: string; output: string; }
};

/** Boolean expression to compare columns of type "Boolean". All fields are combined with logical 'AND'. */
export type Boolean_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['Boolean']['input']>;
  _gt?: InputMaybe<Scalars['Boolean']['input']>;
  _gte?: InputMaybe<Scalars['Boolean']['input']>;
  _in?: InputMaybe<Array<Scalars['Boolean']['input']>>;
  _is_null?: InputMaybe<Scalars['Boolean']['input']>;
  _lt?: InputMaybe<Scalars['Boolean']['input']>;
  _lte?: InputMaybe<Scalars['Boolean']['input']>;
  _neq?: InputMaybe<Scalars['Boolean']['input']>;
  _nin?: InputMaybe<Array<Scalars['Boolean']['input']>>;
};

/** Boolean expression to compare columns of type "Int". All fields are combined with logical 'AND'. */
export type Int_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['Int']['input']>;
  _gt?: InputMaybe<Scalars['Int']['input']>;
  _gte?: InputMaybe<Scalars['Int']['input']>;
  _in?: InputMaybe<Array<Scalars['Int']['input']>>;
  _is_null?: InputMaybe<Scalars['Boolean']['input']>;
  _lt?: InputMaybe<Scalars['Int']['input']>;
  _lte?: InputMaybe<Scalars['Int']['input']>;
  _neq?: InputMaybe<Scalars['Int']['input']>;
  _nin?: InputMaybe<Array<Scalars['Int']['input']>>;
};

export type LoginOutput = {
  access_token: Scalars['String']['output'];
};

export type MessageOutput = {
  message: Scalars['String']['output'];
};

export type PaymentOutput = {
  checkout_url: Scalars['String']['output'];
  tx_ref: Scalars['String']['output'];
};

export type RecipeImageOutput = {
  id: Scalars['Int']['output'];
  image_url: Scalars['String']['output'];
  is_featured: Scalars['Boolean']['output'];
  recipe_id: Scalars['Int']['output'];
};

/** Boolean expression to compare columns of type "String". All fields are combined with logical 'AND'. */
export type String_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['String']['input']>;
  _gt?: InputMaybe<Scalars['String']['input']>;
  _gte?: InputMaybe<Scalars['String']['input']>;
  /** does the column match the given case-insensitive pattern */
  _ilike?: InputMaybe<Scalars['String']['input']>;
  _in?: InputMaybe<Array<Scalars['String']['input']>>;
  /** does the column match the given POSIX regular expression, case insensitive */
  _iregex?: InputMaybe<Scalars['String']['input']>;
  _is_null?: InputMaybe<Scalars['Boolean']['input']>;
  /** does the column match the given pattern */
  _like?: InputMaybe<Scalars['String']['input']>;
  _lt?: InputMaybe<Scalars['String']['input']>;
  _lte?: InputMaybe<Scalars['String']['input']>;
  _neq?: InputMaybe<Scalars['String']['input']>;
  /** does the column NOT match the given case-insensitive pattern */
  _nilike?: InputMaybe<Scalars['String']['input']>;
  _nin?: InputMaybe<Array<Scalars['String']['input']>>;
  /** does the column NOT match the given POSIX regular expression, case insensitive */
  _niregex?: InputMaybe<Scalars['String']['input']>;
  /** does the column NOT match the given pattern */
  _nlike?: InputMaybe<Scalars['String']['input']>;
  /** does the column NOT match the given POSIX regular expression, case sensitive */
  _nregex?: InputMaybe<Scalars['String']['input']>;
  /** does the column NOT match the given SQL regular expression */
  _nsimilar?: InputMaybe<Scalars['String']['input']>;
  /** does the column match the given POSIX regular expression, case sensitive */
  _regex?: InputMaybe<Scalars['String']['input']>;
  /** does the column match the given SQL regular expression */
  _similar?: InputMaybe<Scalars['String']['input']>;
};

export type VerifyPaymentOutput = {
  status: Scalars['String']['output'];
};

/** columns and relationships of "bookmarks" */
export type Bookmarks = {
  created_at: Scalars['timestamptz']['output'];
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
  user_id: Scalars['uuid']['output'];
};

/** aggregated selection of "bookmarks" */
export type Bookmarks_Aggregate = {
  aggregate?: Maybe<Bookmarks_Aggregate_Fields>;
  nodes: Array<Bookmarks>;
};

export type Bookmarks_Aggregate_Bool_Exp = {
  count?: InputMaybe<Bookmarks_Aggregate_Bool_Exp_Count>;
};

export type Bookmarks_Aggregate_Bool_Exp_Count = {
  arguments?: InputMaybe<Array<Bookmarks_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
  filter?: InputMaybe<Bookmarks_Bool_Exp>;
  predicate: Int_Comparison_Exp;
};

/** aggregate fields of "bookmarks" */
export type Bookmarks_Aggregate_Fields = {
  avg?: Maybe<Bookmarks_Avg_Fields>;
  count: Scalars['Int']['output'];
  max?: Maybe<Bookmarks_Max_Fields>;
  min?: Maybe<Bookmarks_Min_Fields>;
  stddev?: Maybe<Bookmarks_Stddev_Fields>;
  stddev_pop?: Maybe<Bookmarks_Stddev_Pop_Fields>;
  stddev_samp?: Maybe<Bookmarks_Stddev_Samp_Fields>;
  sum?: Maybe<Bookmarks_Sum_Fields>;
  var_pop?: Maybe<Bookmarks_Var_Pop_Fields>;
  var_samp?: Maybe<Bookmarks_Var_Samp_Fields>;
  variance?: Maybe<Bookmarks_Variance_Fields>;
};


/** aggregate fields of "bookmarks" */
export type Bookmarks_Aggregate_FieldsCountArgs = {
  columns?: InputMaybe<Array<Bookmarks_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
};

/** order by aggregate values of table "bookmarks" */
export type Bookmarks_Aggregate_Order_By = {
  avg?: InputMaybe<Bookmarks_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Bookmarks_Max_Order_By>;
  min?: InputMaybe<Bookmarks_Min_Order_By>;
  stddev?: InputMaybe<Bookmarks_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Bookmarks_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Bookmarks_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Bookmarks_Sum_Order_By>;
  var_pop?: InputMaybe<Bookmarks_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Bookmarks_Var_Samp_Order_By>;
  variance?: InputMaybe<Bookmarks_Variance_Order_By>;
};

/** input type for inserting array relation for remote table "bookmarks" */
export type Bookmarks_Arr_Rel_Insert_Input = {
  data: Array<Bookmarks_Insert_Input>;
  /** upsert condition */
  on_conflict?: InputMaybe<Bookmarks_On_Conflict>;
};

/** aggregate avg on columns */
export type Bookmarks_Avg_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by avg() on columns of table "bookmarks" */
export type Bookmarks_Avg_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "bookmarks". All fields are combined with a logical 'AND'. */
export type Bookmarks_Bool_Exp = {
  _and?: InputMaybe<Array<Bookmarks_Bool_Exp>>;
  _not?: InputMaybe<Bookmarks_Bool_Exp>;
  _or?: InputMaybe<Array<Bookmarks_Bool_Exp>>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  user_id?: InputMaybe<Uuid_Comparison_Exp>;
};

/** unique or primary key constraints on table "bookmarks" */
export type Bookmarks_Constraint =
  /** unique or primary key constraint on columns "recipe_id", "user_id" */
  | 'bookmarks_pkey';

/** input type for inserting data into table "bookmarks" */
export type Bookmarks_Insert_Input = {
  recipe?: InputMaybe<Recipes_Obj_Rel_Insert_Input>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
};

/** aggregate max on columns */
export type Bookmarks_Max_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by max() on columns of table "bookmarks" */
export type Bookmarks_Max_Order_By = {
  created_at?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** aggregate min on columns */
export type Bookmarks_Min_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by min() on columns of table "bookmarks" */
export type Bookmarks_Min_Order_By = {
  created_at?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "bookmarks" */
export type Bookmarks_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Bookmarks>;
};

/** on_conflict condition type for table "bookmarks" */
export type Bookmarks_On_Conflict = {
  constraint: Bookmarks_Constraint;
  update_columns?: Array<Bookmarks_Update_Column>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};

/** Ordering options when selecting data from "bookmarks". */
export type Bookmarks_Order_By = {
  created_at?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** select columns of table "bookmarks" */
export type Bookmarks_Select_Column =
  /** column name */
  | 'created_at'
  /** column name */
  | 'recipe_id'
  /** column name */
  | 'user_id';

/** aggregate stddev on columns */
export type Bookmarks_Stddev_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev() on columns of table "bookmarks" */
export type Bookmarks_Stddev_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_pop on columns */
export type Bookmarks_Stddev_Pop_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_pop() on columns of table "bookmarks" */
export type Bookmarks_Stddev_Pop_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_samp on columns */
export type Bookmarks_Stddev_Samp_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_samp() on columns of table "bookmarks" */
export type Bookmarks_Stddev_Samp_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "bookmarks" */
export type Bookmarks_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Bookmarks_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Bookmarks_Stream_Cursor_Value_Input = {
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  user_id?: InputMaybe<Scalars['uuid']['input']>;
};

/** aggregate sum on columns */
export type Bookmarks_Sum_Fields = {
  recipe_id?: Maybe<Scalars['Int']['output']>;
};

/** order by sum() on columns of table "bookmarks" */
export type Bookmarks_Sum_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** placeholder for update columns of table "bookmarks" (current role has no relevant permissions) */
export type Bookmarks_Update_Column =
  /** placeholder (do not use) */
  | '_PLACEHOLDER';

/** aggregate var_pop on columns */
export type Bookmarks_Var_Pop_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_pop() on columns of table "bookmarks" */
export type Bookmarks_Var_Pop_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate var_samp on columns */
export type Bookmarks_Var_Samp_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_samp() on columns of table "bookmarks" */
export type Bookmarks_Var_Samp_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate variance on columns */
export type Bookmarks_Variance_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by variance() on columns of table "bookmarks" */
export type Bookmarks_Variance_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** columns and relationships of "categories" */
export type Categories = {
  description: Scalars['String']['output'];
  id: Scalars['Int']['output'];
  name: Scalars['String']['output'];
  /** An array relationship */
  recipes: Array<Recipes>;
  /** An aggregate relationship */
  recipes_aggregate: Recipes_Aggregate;
  slug: Scalars['String']['output'];
};


/** columns and relationships of "categories" */
export type CategoriesRecipesArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


/** columns and relationships of "categories" */
export type CategoriesRecipes_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};

/** aggregated selection of "categories" */
export type Categories_Aggregate = {
  aggregate?: Maybe<Categories_Aggregate_Fields>;
  nodes: Array<Categories>;
};

/** aggregate fields of "categories" */
export type Categories_Aggregate_Fields = {
  avg?: Maybe<Categories_Avg_Fields>;
  count: Scalars['Int']['output'];
  max?: Maybe<Categories_Max_Fields>;
  min?: Maybe<Categories_Min_Fields>;
  stddev?: Maybe<Categories_Stddev_Fields>;
  stddev_pop?: Maybe<Categories_Stddev_Pop_Fields>;
  stddev_samp?: Maybe<Categories_Stddev_Samp_Fields>;
  sum?: Maybe<Categories_Sum_Fields>;
  var_pop?: Maybe<Categories_Var_Pop_Fields>;
  var_samp?: Maybe<Categories_Var_Samp_Fields>;
  variance?: Maybe<Categories_Variance_Fields>;
};


/** aggregate fields of "categories" */
export type Categories_Aggregate_FieldsCountArgs = {
  columns?: InputMaybe<Array<Categories_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
};

/** aggregate avg on columns */
export type Categories_Avg_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
};

/** Boolean expression to filter rows from the table "categories". All fields are combined with a logical 'AND'. */
export type Categories_Bool_Exp = {
  _and?: InputMaybe<Array<Categories_Bool_Exp>>;
  _not?: InputMaybe<Categories_Bool_Exp>;
  _or?: InputMaybe<Array<Categories_Bool_Exp>>;
  description?: InputMaybe<String_Comparison_Exp>;
  id?: InputMaybe<Int_Comparison_Exp>;
  name?: InputMaybe<String_Comparison_Exp>;
  recipes?: InputMaybe<Recipes_Bool_Exp>;
  recipes_aggregate?: InputMaybe<Recipes_Aggregate_Bool_Exp>;
  slug?: InputMaybe<String_Comparison_Exp>;
};

/** aggregate max on columns */
export type Categories_Max_Fields = {
  description?: Maybe<Scalars['String']['output']>;
  id?: Maybe<Scalars['Int']['output']>;
  name?: Maybe<Scalars['String']['output']>;
  slug?: Maybe<Scalars['String']['output']>;
};

/** aggregate min on columns */
export type Categories_Min_Fields = {
  description?: Maybe<Scalars['String']['output']>;
  id?: Maybe<Scalars['Int']['output']>;
  name?: Maybe<Scalars['String']['output']>;
  slug?: Maybe<Scalars['String']['output']>;
};

/** Ordering options when selecting data from "categories". */
export type Categories_Order_By = {
  description?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  name?: InputMaybe<Order_By>;
  recipes_aggregate?: InputMaybe<Recipes_Aggregate_Order_By>;
  slug?: InputMaybe<Order_By>;
};

/** select columns of table "categories" */
export type Categories_Select_Column =
  /** column name */
  | 'description'
  /** column name */
  | 'id'
  /** column name */
  | 'name'
  /** column name */
  | 'slug';

/** aggregate stddev on columns */
export type Categories_Stddev_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
};

/** aggregate stddev_pop on columns */
export type Categories_Stddev_Pop_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
};

/** aggregate stddev_samp on columns */
export type Categories_Stddev_Samp_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
};

/** Streaming cursor of the table "categories" */
export type Categories_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Categories_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Categories_Stream_Cursor_Value_Input = {
  description?: InputMaybe<Scalars['String']['input']>;
  id?: InputMaybe<Scalars['Int']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  slug?: InputMaybe<Scalars['String']['input']>;
};

/** aggregate sum on columns */
export type Categories_Sum_Fields = {
  id?: Maybe<Scalars['Int']['output']>;
};

/** aggregate var_pop on columns */
export type Categories_Var_Pop_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
};

/** aggregate var_samp on columns */
export type Categories_Var_Samp_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
};

/** aggregate variance on columns */
export type Categories_Variance_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
};

/** columns and relationships of "comments" */
export type Comments = {
  /** An object relationship */
  author: Users;
  body: Scalars['String']['output'];
  created_at: Scalars['timestamptz']['output'];
  id: Scalars['Int']['output'];
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
  updated_at: Scalars['timestamptz']['output'];
  user_id: Scalars['uuid']['output'];
};

/** aggregated selection of "comments" */
export type Comments_Aggregate = {
  aggregate?: Maybe<Comments_Aggregate_Fields>;
  nodes: Array<Comments>;
};

export type Comments_Aggregate_Bool_Exp = {
  count?: InputMaybe<Comments_Aggregate_Bool_Exp_Count>;
};

export type Comments_Aggregate_Bool_Exp_Count = {
  arguments?: InputMaybe<Array<Comments_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
  filter?: InputMaybe<Comments_Bool_Exp>;
  predicate: Int_Comparison_Exp;
};

/** aggregate fields of "comments" */
export type Comments_Aggregate_Fields = {
  avg?: Maybe<Comments_Avg_Fields>;
  count: Scalars['Int']['output'];
  max?: Maybe<Comments_Max_Fields>;
  min?: Maybe<Comments_Min_Fields>;
  stddev?: Maybe<Comments_Stddev_Fields>;
  stddev_pop?: Maybe<Comments_Stddev_Pop_Fields>;
  stddev_samp?: Maybe<Comments_Stddev_Samp_Fields>;
  sum?: Maybe<Comments_Sum_Fields>;
  var_pop?: Maybe<Comments_Var_Pop_Fields>;
  var_samp?: Maybe<Comments_Var_Samp_Fields>;
  variance?: Maybe<Comments_Variance_Fields>;
};


/** aggregate fields of "comments" */
export type Comments_Aggregate_FieldsCountArgs = {
  columns?: InputMaybe<Array<Comments_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
};

/** order by aggregate values of table "comments" */
export type Comments_Aggregate_Order_By = {
  avg?: InputMaybe<Comments_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Comments_Max_Order_By>;
  min?: InputMaybe<Comments_Min_Order_By>;
  stddev?: InputMaybe<Comments_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Comments_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Comments_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Comments_Sum_Order_By>;
  var_pop?: InputMaybe<Comments_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Comments_Var_Samp_Order_By>;
  variance?: InputMaybe<Comments_Variance_Order_By>;
};

/** input type for inserting array relation for remote table "comments" */
export type Comments_Arr_Rel_Insert_Input = {
  data: Array<Comments_Insert_Input>;
  /** upsert condition */
  on_conflict?: InputMaybe<Comments_On_Conflict>;
};

/** aggregate avg on columns */
export type Comments_Avg_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by avg() on columns of table "comments" */
export type Comments_Avg_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "comments". All fields are combined with a logical 'AND'. */
export type Comments_Bool_Exp = {
  _and?: InputMaybe<Array<Comments_Bool_Exp>>;
  _not?: InputMaybe<Comments_Bool_Exp>;
  _or?: InputMaybe<Array<Comments_Bool_Exp>>;
  author?: InputMaybe<Users_Bool_Exp>;
  body?: InputMaybe<String_Comparison_Exp>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  id?: InputMaybe<Int_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  updated_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  user_id?: InputMaybe<Uuid_Comparison_Exp>;
};

/** unique or primary key constraints on table "comments" */
export type Comments_Constraint =
  /** unique or primary key constraint on columns "id" */
  | 'comments_pkey';

/** input type for inserting data into table "comments" */
export type Comments_Insert_Input = {
  body?: InputMaybe<Scalars['String']['input']>;
  recipe?: InputMaybe<Recipes_Obj_Rel_Insert_Input>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
};

/** aggregate max on columns */
export type Comments_Max_Fields = {
  body?: Maybe<Scalars['String']['output']>;
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  id?: Maybe<Scalars['Int']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  updated_at?: Maybe<Scalars['timestamptz']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by max() on columns of table "comments" */
export type Comments_Max_Order_By = {
  body?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** aggregate min on columns */
export type Comments_Min_Fields = {
  body?: Maybe<Scalars['String']['output']>;
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  id?: Maybe<Scalars['Int']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  updated_at?: Maybe<Scalars['timestamptz']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by min() on columns of table "comments" */
export type Comments_Min_Order_By = {
  body?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "comments" */
export type Comments_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Comments>;
};

/** on_conflict condition type for table "comments" */
export type Comments_On_Conflict = {
  constraint: Comments_Constraint;
  update_columns?: Array<Comments_Update_Column>;
  where?: InputMaybe<Comments_Bool_Exp>;
};

/** Ordering options when selecting data from "comments". */
export type Comments_Order_By = {
  author?: InputMaybe<Users_Order_By>;
  body?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** primary key columns input for table: comments */
export type Comments_Pk_Columns_Input = {
  id: Scalars['Int']['input'];
};

/** select columns of table "comments" */
export type Comments_Select_Column =
  /** column name */
  | 'body'
  /** column name */
  | 'created_at'
  /** column name */
  | 'id'
  /** column name */
  | 'recipe_id'
  /** column name */
  | 'updated_at'
  /** column name */
  | 'user_id';

/** input type for updating data in table "comments" */
export type Comments_Set_Input = {
  body?: InputMaybe<Scalars['String']['input']>;
};

/** aggregate stddev on columns */
export type Comments_Stddev_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev() on columns of table "comments" */
export type Comments_Stddev_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_pop on columns */
export type Comments_Stddev_Pop_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_pop() on columns of table "comments" */
export type Comments_Stddev_Pop_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_samp on columns */
export type Comments_Stddev_Samp_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_samp() on columns of table "comments" */
export type Comments_Stddev_Samp_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "comments" */
export type Comments_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Comments_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Comments_Stream_Cursor_Value_Input = {
  body?: InputMaybe<Scalars['String']['input']>;
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  id?: InputMaybe<Scalars['Int']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  updated_at?: InputMaybe<Scalars['timestamptz']['input']>;
  user_id?: InputMaybe<Scalars['uuid']['input']>;
};

/** aggregate sum on columns */
export type Comments_Sum_Fields = {
  id?: Maybe<Scalars['Int']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
};

/** order by sum() on columns of table "comments" */
export type Comments_Sum_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** update columns of table "comments" */
export type Comments_Update_Column =
  /** column name */
  | 'body';

export type Comments_Updates = {
  /** sets the columns of the filtered rows to the given values */
  _set?: InputMaybe<Comments_Set_Input>;
  /** filter the rows which have to be updated */
  where: Comments_Bool_Exp;
};

/** aggregate var_pop on columns */
export type Comments_Var_Pop_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_pop() on columns of table "comments" */
export type Comments_Var_Pop_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate var_samp on columns */
export type Comments_Var_Samp_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_samp() on columns of table "comments" */
export type Comments_Var_Samp_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate variance on columns */
export type Comments_Variance_Fields = {
  id?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by variance() on columns of table "comments" */
export type Comments_Variance_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** ordering argument of a cursor */
export type Cursor_Ordering =
  /** ascending ordering of the cursor */
  | 'ASC'
  /** descending ordering of the cursor */
  | 'DESC';

/** columns and relationships of "likes" */
export type Likes = {
  created_at: Scalars['timestamptz']['output'];
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
  /** An object relationship */
  user: Users;
  user_id: Scalars['uuid']['output'];
};

/** aggregated selection of "likes" */
export type Likes_Aggregate = {
  aggregate?: Maybe<Likes_Aggregate_Fields>;
  nodes: Array<Likes>;
};

export type Likes_Aggregate_Bool_Exp = {
  count?: InputMaybe<Likes_Aggregate_Bool_Exp_Count>;
};

export type Likes_Aggregate_Bool_Exp_Count = {
  arguments?: InputMaybe<Array<Likes_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
  filter?: InputMaybe<Likes_Bool_Exp>;
  predicate: Int_Comparison_Exp;
};

/** aggregate fields of "likes" */
export type Likes_Aggregate_Fields = {
  avg?: Maybe<Likes_Avg_Fields>;
  count: Scalars['Int']['output'];
  max?: Maybe<Likes_Max_Fields>;
  min?: Maybe<Likes_Min_Fields>;
  stddev?: Maybe<Likes_Stddev_Fields>;
  stddev_pop?: Maybe<Likes_Stddev_Pop_Fields>;
  stddev_samp?: Maybe<Likes_Stddev_Samp_Fields>;
  sum?: Maybe<Likes_Sum_Fields>;
  var_pop?: Maybe<Likes_Var_Pop_Fields>;
  var_samp?: Maybe<Likes_Var_Samp_Fields>;
  variance?: Maybe<Likes_Variance_Fields>;
};


/** aggregate fields of "likes" */
export type Likes_Aggregate_FieldsCountArgs = {
  columns?: InputMaybe<Array<Likes_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
};

/** order by aggregate values of table "likes" */
export type Likes_Aggregate_Order_By = {
  avg?: InputMaybe<Likes_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Likes_Max_Order_By>;
  min?: InputMaybe<Likes_Min_Order_By>;
  stddev?: InputMaybe<Likes_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Likes_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Likes_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Likes_Sum_Order_By>;
  var_pop?: InputMaybe<Likes_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Likes_Var_Samp_Order_By>;
  variance?: InputMaybe<Likes_Variance_Order_By>;
};

/** input type for inserting array relation for remote table "likes" */
export type Likes_Arr_Rel_Insert_Input = {
  data: Array<Likes_Insert_Input>;
  /** upsert condition */
  on_conflict?: InputMaybe<Likes_On_Conflict>;
};

/** aggregate avg on columns */
export type Likes_Avg_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by avg() on columns of table "likes" */
export type Likes_Avg_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "likes". All fields are combined with a logical 'AND'. */
export type Likes_Bool_Exp = {
  _and?: InputMaybe<Array<Likes_Bool_Exp>>;
  _not?: InputMaybe<Likes_Bool_Exp>;
  _or?: InputMaybe<Array<Likes_Bool_Exp>>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  user?: InputMaybe<Users_Bool_Exp>;
  user_id?: InputMaybe<Uuid_Comparison_Exp>;
};

/** unique or primary key constraints on table "likes" */
export type Likes_Constraint =
  /** unique or primary key constraint on columns "recipe_id", "user_id" */
  | 'likes_pkey';

/** input type for inserting data into table "likes" */
export type Likes_Insert_Input = {
  recipe?: InputMaybe<Recipes_Obj_Rel_Insert_Input>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
};

/** aggregate max on columns */
export type Likes_Max_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by max() on columns of table "likes" */
export type Likes_Max_Order_By = {
  created_at?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** aggregate min on columns */
export type Likes_Min_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by min() on columns of table "likes" */
export type Likes_Min_Order_By = {
  created_at?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "likes" */
export type Likes_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Likes>;
};

/** on_conflict condition type for table "likes" */
export type Likes_On_Conflict = {
  constraint: Likes_Constraint;
  update_columns?: Array<Likes_Update_Column>;
  where?: InputMaybe<Likes_Bool_Exp>;
};

/** Ordering options when selecting data from "likes". */
export type Likes_Order_By = {
  created_at?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  user?: InputMaybe<Users_Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** select columns of table "likes" */
export type Likes_Select_Column =
  /** column name */
  | 'created_at'
  /** column name */
  | 'recipe_id'
  /** column name */
  | 'user_id';

/** aggregate stddev on columns */
export type Likes_Stddev_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev() on columns of table "likes" */
export type Likes_Stddev_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_pop on columns */
export type Likes_Stddev_Pop_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_pop() on columns of table "likes" */
export type Likes_Stddev_Pop_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_samp on columns */
export type Likes_Stddev_Samp_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_samp() on columns of table "likes" */
export type Likes_Stddev_Samp_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "likes" */
export type Likes_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Likes_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Likes_Stream_Cursor_Value_Input = {
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  user_id?: InputMaybe<Scalars['uuid']['input']>;
};

/** aggregate sum on columns */
export type Likes_Sum_Fields = {
  recipe_id?: Maybe<Scalars['Int']['output']>;
};

/** order by sum() on columns of table "likes" */
export type Likes_Sum_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** placeholder for update columns of table "likes" (current role has no relevant permissions) */
export type Likes_Update_Column =
  /** placeholder (do not use) */
  | '_PLACEHOLDER';

/** aggregate var_pop on columns */
export type Likes_Var_Pop_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_pop() on columns of table "likes" */
export type Likes_Var_Pop_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate var_samp on columns */
export type Likes_Var_Samp_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_samp() on columns of table "likes" */
export type Likes_Var_Samp_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate variance on columns */
export type Likes_Variance_Fields = {
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by variance() on columns of table "likes" */
export type Likes_Variance_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** mutation root */
export type Mutation_Root = {
  /** delete data from the table: "bookmarks" */
  delete_bookmarks?: Maybe<Bookmarks_Mutation_Response>;
  /** delete single row from the table: "bookmarks" */
  delete_bookmarks_by_pk?: Maybe<Bookmarks>;
  /** delete data from the table: "comments" */
  delete_comments?: Maybe<Comments_Mutation_Response>;
  /** delete single row from the table: "comments" */
  delete_comments_by_pk?: Maybe<Comments>;
  /** delete data from the table: "likes" */
  delete_likes?: Maybe<Likes_Mutation_Response>;
  /** delete single row from the table: "likes" */
  delete_likes_by_pk?: Maybe<Likes>;
  /** delete data from the table: "ratings" */
  delete_ratings?: Maybe<Ratings_Mutation_Response>;
  /** delete single row from the table: "ratings" */
  delete_ratings_by_pk?: Maybe<Ratings>;
  delete_recipe?: Maybe<MessageOutput>;
  delete_recipe_image?: Maybe<MessageOutput>;
  /** delete data from the table: "recipe_ingredients" */
  delete_recipe_ingredients?: Maybe<Recipe_Ingredients_Mutation_Response>;
  /** delete single row from the table: "recipe_ingredients" */
  delete_recipe_ingredients_by_pk?: Maybe<Recipe_Ingredients>;
  /** delete data from the table: "recipe_steps" */
  delete_recipe_steps?: Maybe<Recipe_Steps_Mutation_Response>;
  /** delete single row from the table: "recipe_steps" */
  delete_recipe_steps_by_pk?: Maybe<Recipe_Steps>;
  /** delete data from the table: "recipe_tags" */
  delete_recipe_tags?: Maybe<Recipe_Tags_Mutation_Response>;
  /** delete single row from the table: "recipe_tags" */
  delete_recipe_tags_by_pk?: Maybe<Recipe_Tags>;
  /** delete data from the table: "recipes" */
  delete_recipes?: Maybe<Recipes_Mutation_Response>;
  /** delete single row from the table: "recipes" */
  delete_recipes_by_pk?: Maybe<Recipes>;
  forgot_password?: Maybe<MessageOutput>;
  initiate_payment?: Maybe<PaymentOutput>;
  /** insert data into the table: "bookmarks" */
  insert_bookmarks?: Maybe<Bookmarks_Mutation_Response>;
  /** insert a single row into the table: "bookmarks" */
  insert_bookmarks_one?: Maybe<Bookmarks>;
  /** insert data into the table: "comments" */
  insert_comments?: Maybe<Comments_Mutation_Response>;
  /** insert a single row into the table: "comments" */
  insert_comments_one?: Maybe<Comments>;
  /** insert data into the table: "likes" */
  insert_likes?: Maybe<Likes_Mutation_Response>;
  /** insert a single row into the table: "likes" */
  insert_likes_one?: Maybe<Likes>;
  /** insert data into the table: "ratings" */
  insert_ratings?: Maybe<Ratings_Mutation_Response>;
  /** insert a single row into the table: "ratings" */
  insert_ratings_one?: Maybe<Ratings>;
  /** insert data into the table: "recipe_ingredients" */
  insert_recipe_ingredients?: Maybe<Recipe_Ingredients_Mutation_Response>;
  /** insert a single row into the table: "recipe_ingredients" */
  insert_recipe_ingredients_one?: Maybe<Recipe_Ingredients>;
  /** insert data into the table: "recipe_steps" */
  insert_recipe_steps?: Maybe<Recipe_Steps_Mutation_Response>;
  /** insert a single row into the table: "recipe_steps" */
  insert_recipe_steps_one?: Maybe<Recipe_Steps>;
  /** insert data into the table: "recipe_tags" */
  insert_recipe_tags?: Maybe<Recipe_Tags_Mutation_Response>;
  /** insert a single row into the table: "recipe_tags" */
  insert_recipe_tags_one?: Maybe<Recipe_Tags>;
  /** insert data into the table: "recipes" */
  insert_recipes?: Maybe<Recipes_Mutation_Response>;
  /** insert a single row into the table: "recipes" */
  insert_recipes_one?: Maybe<Recipes>;
  login?: Maybe<LoginOutput>;
  logout?: Maybe<MessageOutput>;
  refresh_token?: Maybe<LoginOutput>;
  register?: Maybe<MessageOutput>;
  reset_password?: Maybe<MessageOutput>;
  /** update data of the table: "comments" */
  update_comments?: Maybe<Comments_Mutation_Response>;
  /** update single row of the table: "comments" */
  update_comments_by_pk?: Maybe<Comments>;
  /** update multiples rows of table: "comments" */
  update_comments_many?: Maybe<Array<Maybe<Comments_Mutation_Response>>>;
  /** update data of the table: "ratings" */
  update_ratings?: Maybe<Ratings_Mutation_Response>;
  /** update single row of the table: "ratings" */
  update_ratings_by_pk?: Maybe<Ratings>;
  /** update multiples rows of table: "ratings" */
  update_ratings_many?: Maybe<Array<Maybe<Ratings_Mutation_Response>>>;
  /** update data of the table: "recipe_images" */
  update_recipe_images?: Maybe<Recipe_Images_Mutation_Response>;
  /** update single row of the table: "recipe_images" */
  update_recipe_images_by_pk?: Maybe<Recipe_Images>;
  /** update multiples rows of table: "recipe_images" */
  update_recipe_images_many?: Maybe<Array<Maybe<Recipe_Images_Mutation_Response>>>;
  /** update data of the table: "recipe_ingredients" */
  update_recipe_ingredients?: Maybe<Recipe_Ingredients_Mutation_Response>;
  /** update single row of the table: "recipe_ingredients" */
  update_recipe_ingredients_by_pk?: Maybe<Recipe_Ingredients>;
  /** update multiples rows of table: "recipe_ingredients" */
  update_recipe_ingredients_many?: Maybe<Array<Maybe<Recipe_Ingredients_Mutation_Response>>>;
  /** update data of the table: "recipe_steps" */
  update_recipe_steps?: Maybe<Recipe_Steps_Mutation_Response>;
  /** update single row of the table: "recipe_steps" */
  update_recipe_steps_by_pk?: Maybe<Recipe_Steps>;
  /** update multiples rows of table: "recipe_steps" */
  update_recipe_steps_many?: Maybe<Array<Maybe<Recipe_Steps_Mutation_Response>>>;
  /** update data of the table: "recipes" */
  update_recipes?: Maybe<Recipes_Mutation_Response>;
  /** update single row of the table: "recipes" */
  update_recipes_by_pk?: Maybe<Recipes>;
  /** update multiples rows of table: "recipes" */
  update_recipes_many?: Maybe<Array<Maybe<Recipes_Mutation_Response>>>;
  upload_recipe_image?: Maybe<RecipeImageOutput>;
  verify_payment?: Maybe<VerifyPaymentOutput>;
};


/** mutation root */
export type Mutation_RootDelete_BookmarksArgs = {
  where: Bookmarks_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Bookmarks_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


/** mutation root */
export type Mutation_RootDelete_CommentsArgs = {
  where: Comments_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Comments_By_PkArgs = {
  id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootDelete_LikesArgs = {
  where: Likes_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Likes_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


/** mutation root */
export type Mutation_RootDelete_RatingsArgs = {
  where: Ratings_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Ratings_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


/** mutation root */
export type Mutation_RootDelete_RecipeArgs = {
  recipe_id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootDelete_Recipe_ImageArgs = {
  image_id: Scalars['Int']['input'];
  recipe_id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootDelete_Recipe_IngredientsArgs = {
  where: Recipe_Ingredients_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Recipe_Ingredients_By_PkArgs = {
  id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootDelete_Recipe_StepsArgs = {
  where: Recipe_Steps_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Recipe_Steps_By_PkArgs = {
  id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootDelete_Recipe_TagsArgs = {
  where: Recipe_Tags_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Recipe_Tags_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  tag: Scalars['String']['input'];
};


/** mutation root */
export type Mutation_RootDelete_RecipesArgs = {
  where: Recipes_Bool_Exp;
};


/** mutation root */
export type Mutation_RootDelete_Recipes_By_PkArgs = {
  id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootForgot_PasswordArgs = {
  email: Scalars['String']['input'];
};


/** mutation root */
export type Mutation_RootInitiate_PaymentArgs = {
  recipe_id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootInsert_BookmarksArgs = {
  objects: Array<Bookmarks_Insert_Input>;
  on_conflict?: InputMaybe<Bookmarks_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Bookmarks_OneArgs = {
  object: Bookmarks_Insert_Input;
  on_conflict?: InputMaybe<Bookmarks_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_CommentsArgs = {
  objects: Array<Comments_Insert_Input>;
  on_conflict?: InputMaybe<Comments_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Comments_OneArgs = {
  object: Comments_Insert_Input;
  on_conflict?: InputMaybe<Comments_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_LikesArgs = {
  objects: Array<Likes_Insert_Input>;
  on_conflict?: InputMaybe<Likes_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Likes_OneArgs = {
  object: Likes_Insert_Input;
  on_conflict?: InputMaybe<Likes_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_RatingsArgs = {
  objects: Array<Ratings_Insert_Input>;
  on_conflict?: InputMaybe<Ratings_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Ratings_OneArgs = {
  object: Ratings_Insert_Input;
  on_conflict?: InputMaybe<Ratings_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Recipe_IngredientsArgs = {
  objects: Array<Recipe_Ingredients_Insert_Input>;
  on_conflict?: InputMaybe<Recipe_Ingredients_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Recipe_Ingredients_OneArgs = {
  object: Recipe_Ingredients_Insert_Input;
  on_conflict?: InputMaybe<Recipe_Ingredients_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Recipe_StepsArgs = {
  objects: Array<Recipe_Steps_Insert_Input>;
  on_conflict?: InputMaybe<Recipe_Steps_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Recipe_Steps_OneArgs = {
  object: Recipe_Steps_Insert_Input;
  on_conflict?: InputMaybe<Recipe_Steps_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Recipe_TagsArgs = {
  objects: Array<Recipe_Tags_Insert_Input>;
  on_conflict?: InputMaybe<Recipe_Tags_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Recipe_Tags_OneArgs = {
  object: Recipe_Tags_Insert_Input;
  on_conflict?: InputMaybe<Recipe_Tags_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_RecipesArgs = {
  objects: Array<Recipes_Insert_Input>;
  on_conflict?: InputMaybe<Recipes_On_Conflict>;
};


/** mutation root */
export type Mutation_RootInsert_Recipes_OneArgs = {
  object: Recipes_Insert_Input;
  on_conflict?: InputMaybe<Recipes_On_Conflict>;
};


/** mutation root */
export type Mutation_RootLoginArgs = {
  email: Scalars['String']['input'];
  password: Scalars['String']['input'];
};


/** mutation root */
export type Mutation_RootRegisterArgs = {
  email: Scalars['String']['input'];
  name: Scalars['String']['input'];
  password: Scalars['String']['input'];
};


/** mutation root */
export type Mutation_RootReset_PasswordArgs = {
  password: Scalars['String']['input'];
  token: Scalars['String']['input'];
};


/** mutation root */
export type Mutation_RootUpdate_CommentsArgs = {
  _set?: InputMaybe<Comments_Set_Input>;
  where: Comments_Bool_Exp;
};


/** mutation root */
export type Mutation_RootUpdate_Comments_By_PkArgs = {
  _set?: InputMaybe<Comments_Set_Input>;
  pk_columns: Comments_Pk_Columns_Input;
};


/** mutation root */
export type Mutation_RootUpdate_Comments_ManyArgs = {
  updates: Array<Comments_Updates>;
};


/** mutation root */
export type Mutation_RootUpdate_RatingsArgs = {
  _inc?: InputMaybe<Ratings_Inc_Input>;
  _set?: InputMaybe<Ratings_Set_Input>;
  where: Ratings_Bool_Exp;
};


/** mutation root */
export type Mutation_RootUpdate_Ratings_By_PkArgs = {
  _inc?: InputMaybe<Ratings_Inc_Input>;
  _set?: InputMaybe<Ratings_Set_Input>;
  pk_columns: Ratings_Pk_Columns_Input;
};


/** mutation root */
export type Mutation_RootUpdate_Ratings_ManyArgs = {
  updates: Array<Ratings_Updates>;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_ImagesArgs = {
  _set?: InputMaybe<Recipe_Images_Set_Input>;
  where: Recipe_Images_Bool_Exp;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_Images_By_PkArgs = {
  _set?: InputMaybe<Recipe_Images_Set_Input>;
  pk_columns: Recipe_Images_Pk_Columns_Input;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_Images_ManyArgs = {
  updates: Array<Recipe_Images_Updates>;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_IngredientsArgs = {
  _inc?: InputMaybe<Recipe_Ingredients_Inc_Input>;
  _set?: InputMaybe<Recipe_Ingredients_Set_Input>;
  where: Recipe_Ingredients_Bool_Exp;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_Ingredients_By_PkArgs = {
  _inc?: InputMaybe<Recipe_Ingredients_Inc_Input>;
  _set?: InputMaybe<Recipe_Ingredients_Set_Input>;
  pk_columns: Recipe_Ingredients_Pk_Columns_Input;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_Ingredients_ManyArgs = {
  updates: Array<Recipe_Ingredients_Updates>;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_StepsArgs = {
  _inc?: InputMaybe<Recipe_Steps_Inc_Input>;
  _set?: InputMaybe<Recipe_Steps_Set_Input>;
  where: Recipe_Steps_Bool_Exp;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_Steps_By_PkArgs = {
  _inc?: InputMaybe<Recipe_Steps_Inc_Input>;
  _set?: InputMaybe<Recipe_Steps_Set_Input>;
  pk_columns: Recipe_Steps_Pk_Columns_Input;
};


/** mutation root */
export type Mutation_RootUpdate_Recipe_Steps_ManyArgs = {
  updates: Array<Recipe_Steps_Updates>;
};


/** mutation root */
export type Mutation_RootUpdate_RecipesArgs = {
  _inc?: InputMaybe<Recipes_Inc_Input>;
  _set?: InputMaybe<Recipes_Set_Input>;
  where: Recipes_Bool_Exp;
};


/** mutation root */
export type Mutation_RootUpdate_Recipes_By_PkArgs = {
  _inc?: InputMaybe<Recipes_Inc_Input>;
  _set?: InputMaybe<Recipes_Set_Input>;
  pk_columns: Recipes_Pk_Columns_Input;
};


/** mutation root */
export type Mutation_RootUpdate_Recipes_ManyArgs = {
  updates: Array<Recipes_Updates>;
};


/** mutation root */
export type Mutation_RootUpload_Recipe_ImageArgs = {
  content_base64: Scalars['String']['input'];
  filename: Scalars['String']['input'];
  recipe_id: Scalars['Int']['input'];
};


/** mutation root */
export type Mutation_RootVerify_PaymentArgs = {
  tx_ref: Scalars['String']['input'];
};

/** Boolean expression to compare columns of type "numeric". All fields are combined with logical 'AND'. */
export type Numeric_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['numeric']['input']>;
  _gt?: InputMaybe<Scalars['numeric']['input']>;
  _gte?: InputMaybe<Scalars['numeric']['input']>;
  _in?: InputMaybe<Array<Scalars['numeric']['input']>>;
  _is_null?: InputMaybe<Scalars['Boolean']['input']>;
  _lt?: InputMaybe<Scalars['numeric']['input']>;
  _lte?: InputMaybe<Scalars['numeric']['input']>;
  _neq?: InputMaybe<Scalars['numeric']['input']>;
  _nin?: InputMaybe<Array<Scalars['numeric']['input']>>;
};

/** column ordering options */
export type Order_By =
  /** in ascending order, nulls last */
  | 'asc'
  /** in ascending order, nulls first */
  | 'asc_nulls_first'
  /** in ascending order, nulls last */
  | 'asc_nulls_last'
  /** in descending order, nulls first */
  | 'desc'
  /** in descending order, nulls first */
  | 'desc_nulls_first'
  /** in descending order, nulls last */
  | 'desc_nulls_last';

/** columns and relationships of "purchases" */
export type Purchases = {
  amount: Scalars['numeric']['output'];
  created_at: Scalars['timestamptz']['output'];
  id: Scalars['Int']['output'];
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
  status: Scalars['String']['output'];
};

/** order by aggregate values of table "purchases" */
export type Purchases_Aggregate_Order_By = {
  avg?: InputMaybe<Purchases_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Purchases_Max_Order_By>;
  min?: InputMaybe<Purchases_Min_Order_By>;
  stddev?: InputMaybe<Purchases_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Purchases_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Purchases_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Purchases_Sum_Order_By>;
  var_pop?: InputMaybe<Purchases_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Purchases_Var_Samp_Order_By>;
  variance?: InputMaybe<Purchases_Variance_Order_By>;
};

/** order by avg() on columns of table "purchases" */
export type Purchases_Avg_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "purchases". All fields are combined with a logical 'AND'. */
export type Purchases_Bool_Exp = {
  _and?: InputMaybe<Array<Purchases_Bool_Exp>>;
  _not?: InputMaybe<Purchases_Bool_Exp>;
  _or?: InputMaybe<Array<Purchases_Bool_Exp>>;
  amount?: InputMaybe<Numeric_Comparison_Exp>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  id?: InputMaybe<Int_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  status?: InputMaybe<String_Comparison_Exp>;
};

/** order by max() on columns of table "purchases" */
export type Purchases_Max_Order_By = {
  amount?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  status?: InputMaybe<Order_By>;
};

/** order by min() on columns of table "purchases" */
export type Purchases_Min_Order_By = {
  amount?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  status?: InputMaybe<Order_By>;
};

/** Ordering options when selecting data from "purchases". */
export type Purchases_Order_By = {
  amount?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  status?: InputMaybe<Order_By>;
};

/** select columns of table "purchases" */
export type Purchases_Select_Column =
  /** column name */
  | 'amount'
  /** column name */
  | 'created_at'
  /** column name */
  | 'id'
  /** column name */
  | 'recipe_id'
  /** column name */
  | 'status';

/** order by stddev() on columns of table "purchases" */
export type Purchases_Stddev_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_pop() on columns of table "purchases" */
export type Purchases_Stddev_Pop_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_samp() on columns of table "purchases" */
export type Purchases_Stddev_Samp_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "purchases" */
export type Purchases_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Purchases_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Purchases_Stream_Cursor_Value_Input = {
  amount?: InputMaybe<Scalars['numeric']['input']>;
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  id?: InputMaybe<Scalars['Int']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  status?: InputMaybe<Scalars['String']['input']>;
};

/** order by sum() on columns of table "purchases" */
export type Purchases_Sum_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by var_pop() on columns of table "purchases" */
export type Purchases_Var_Pop_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by var_samp() on columns of table "purchases" */
export type Purchases_Var_Samp_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by variance() on columns of table "purchases" */
export type Purchases_Variance_Order_By = {
  amount?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

export type Query_Root = {
  /** An array relationship */
  bookmarks: Array<Bookmarks>;
  /** An aggregate relationship */
  bookmarks_aggregate: Bookmarks_Aggregate;
  /** fetch data from the table: "bookmarks" using primary key columns */
  bookmarks_by_pk?: Maybe<Bookmarks>;
  /** fetch data from the table: "categories" */
  categories: Array<Categories>;
  /** fetch aggregated fields from the table: "categories" */
  categories_aggregate: Categories_Aggregate;
  /** fetch data from the table: "categories" using primary key columns */
  categories_by_pk?: Maybe<Categories>;
  /** An array relationship */
  comments: Array<Comments>;
  /** An aggregate relationship */
  comments_aggregate: Comments_Aggregate;
  /** fetch data from the table: "comments" using primary key columns */
  comments_by_pk?: Maybe<Comments>;
  /** An array relationship */
  likes: Array<Likes>;
  /** An aggregate relationship */
  likes_aggregate: Likes_Aggregate;
  /** fetch data from the table: "likes" using primary key columns */
  likes_by_pk?: Maybe<Likes>;
  /** An array relationship */
  purchases: Array<Purchases>;
  /** fetch data from the table: "purchases" using primary key columns */
  purchases_by_pk?: Maybe<Purchases>;
  /** An array relationship */
  ratings: Array<Ratings>;
  /** An aggregate relationship */
  ratings_aggregate: Ratings_Aggregate;
  /** fetch data from the table: "ratings" using primary key columns */
  ratings_by_pk?: Maybe<Ratings>;
  /** An array relationship */
  recipe_images: Array<Recipe_Images>;
  /** fetch data from the table: "recipe_images" using primary key columns */
  recipe_images_by_pk?: Maybe<Recipe_Images>;
  /** An array relationship */
  recipe_ingredients: Array<Recipe_Ingredients>;
  /** fetch data from the table: "recipe_ingredients" using primary key columns */
  recipe_ingredients_by_pk?: Maybe<Recipe_Ingredients>;
  /** An array relationship */
  recipe_steps: Array<Recipe_Steps>;
  /** fetch data from the table: "recipe_steps" using primary key columns */
  recipe_steps_by_pk?: Maybe<Recipe_Steps>;
  /** An array relationship */
  recipe_tags: Array<Recipe_Tags>;
  /** fetch data from the table: "recipe_tags" using primary key columns */
  recipe_tags_by_pk?: Maybe<Recipe_Tags>;
  /** An array relationship */
  recipes: Array<Recipes>;
  /** An aggregate relationship */
  recipes_aggregate: Recipes_Aggregate;
  /** fetch data from the table: "recipes" using primary key columns */
  recipes_by_pk?: Maybe<Recipes>;
  /** execute function "related_recipes" which returns "recipes" */
  related_recipes: Array<Recipes>;
  /** execute function "related_recipes" and query aggregates on result of table type "recipes" */
  related_recipes_aggregate: Recipes_Aggregate;
  /** execute function "search_recipes" which returns "recipes" */
  search_recipes: Array<Recipes>;
  /** execute function "search_recipes" and query aggregates on result of table type "recipes" */
  search_recipes_aggregate: Recipes_Aggregate;
  /** fetch data from the table: "users" */
  users: Array<Users>;
  /** fetch aggregated fields from the table: "users" */
  users_aggregate: Users_Aggregate;
  /** fetch data from the table: "users" using primary key columns */
  users_by_pk?: Maybe<Users>;
};


export type Query_RootBookmarksArgs = {
  distinct_on?: InputMaybe<Array<Bookmarks_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Bookmarks_Order_By>>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};


export type Query_RootBookmarks_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Bookmarks_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Bookmarks_Order_By>>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};


export type Query_RootBookmarks_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


export type Query_RootCategoriesArgs = {
  distinct_on?: InputMaybe<Array<Categories_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Categories_Order_By>>;
  where?: InputMaybe<Categories_Bool_Exp>;
};


export type Query_RootCategories_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Categories_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Categories_Order_By>>;
  where?: InputMaybe<Categories_Bool_Exp>;
};


export type Query_RootCategories_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Query_RootCommentsArgs = {
  distinct_on?: InputMaybe<Array<Comments_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Comments_Order_By>>;
  where?: InputMaybe<Comments_Bool_Exp>;
};


export type Query_RootComments_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Comments_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Comments_Order_By>>;
  where?: InputMaybe<Comments_Bool_Exp>;
};


export type Query_RootComments_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Query_RootLikesArgs = {
  distinct_on?: InputMaybe<Array<Likes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Likes_Order_By>>;
  where?: InputMaybe<Likes_Bool_Exp>;
};


export type Query_RootLikes_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Likes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Likes_Order_By>>;
  where?: InputMaybe<Likes_Bool_Exp>;
};


export type Query_RootLikes_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


export type Query_RootPurchasesArgs = {
  distinct_on?: InputMaybe<Array<Purchases_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Purchases_Order_By>>;
  where?: InputMaybe<Purchases_Bool_Exp>;
};


export type Query_RootPurchases_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Query_RootRatingsArgs = {
  distinct_on?: InputMaybe<Array<Ratings_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Ratings_Order_By>>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};


export type Query_RootRatings_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Ratings_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Ratings_Order_By>>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};


export type Query_RootRatings_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


export type Query_RootRecipe_ImagesArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Images_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Images_Order_By>>;
  where?: InputMaybe<Recipe_Images_Bool_Exp>;
};


export type Query_RootRecipe_Images_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Query_RootRecipe_IngredientsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Ingredients_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Ingredients_Order_By>>;
  where?: InputMaybe<Recipe_Ingredients_Bool_Exp>;
};


export type Query_RootRecipe_Ingredients_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Query_RootRecipe_StepsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Steps_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Steps_Order_By>>;
  where?: InputMaybe<Recipe_Steps_Bool_Exp>;
};


export type Query_RootRecipe_Steps_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Query_RootRecipe_TagsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Tags_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Tags_Order_By>>;
  where?: InputMaybe<Recipe_Tags_Bool_Exp>;
};


export type Query_RootRecipe_Tags_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  tag: Scalars['String']['input'];
};


export type Query_RootRecipesArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Query_RootRecipes_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Query_RootRecipes_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Query_RootRelated_RecipesArgs = {
  args: Related_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Query_RootRelated_Recipes_AggregateArgs = {
  args: Related_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Query_RootSearch_RecipesArgs = {
  args: Search_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Query_RootSearch_Recipes_AggregateArgs = {
  args: Search_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Query_RootUsersArgs = {
  distinct_on?: InputMaybe<Array<Users_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Users_Order_By>>;
  where?: InputMaybe<Users_Bool_Exp>;
};


export type Query_RootUsers_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Users_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Users_Order_By>>;
  where?: InputMaybe<Users_Bool_Exp>;
};


export type Query_RootUsers_By_PkArgs = {
  id: Scalars['uuid']['input'];
};

/** columns and relationships of "ratings" */
export type Ratings = {
  created_at: Scalars['timestamptz']['output'];
  rating: Scalars['smallint']['output'];
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
  updated_at: Scalars['timestamptz']['output'];
  /** An object relationship */
  user: Users;
  user_id: Scalars['uuid']['output'];
};

/** aggregated selection of "ratings" */
export type Ratings_Aggregate = {
  aggregate?: Maybe<Ratings_Aggregate_Fields>;
  nodes: Array<Ratings>;
};

export type Ratings_Aggregate_Bool_Exp = {
  count?: InputMaybe<Ratings_Aggregate_Bool_Exp_Count>;
};

export type Ratings_Aggregate_Bool_Exp_Count = {
  arguments?: InputMaybe<Array<Ratings_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
  filter?: InputMaybe<Ratings_Bool_Exp>;
  predicate: Int_Comparison_Exp;
};

/** aggregate fields of "ratings" */
export type Ratings_Aggregate_Fields = {
  avg?: Maybe<Ratings_Avg_Fields>;
  count: Scalars['Int']['output'];
  max?: Maybe<Ratings_Max_Fields>;
  min?: Maybe<Ratings_Min_Fields>;
  stddev?: Maybe<Ratings_Stddev_Fields>;
  stddev_pop?: Maybe<Ratings_Stddev_Pop_Fields>;
  stddev_samp?: Maybe<Ratings_Stddev_Samp_Fields>;
  sum?: Maybe<Ratings_Sum_Fields>;
  var_pop?: Maybe<Ratings_Var_Pop_Fields>;
  var_samp?: Maybe<Ratings_Var_Samp_Fields>;
  variance?: Maybe<Ratings_Variance_Fields>;
};


/** aggregate fields of "ratings" */
export type Ratings_Aggregate_FieldsCountArgs = {
  columns?: InputMaybe<Array<Ratings_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
};

/** order by aggregate values of table "ratings" */
export type Ratings_Aggregate_Order_By = {
  avg?: InputMaybe<Ratings_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Ratings_Max_Order_By>;
  min?: InputMaybe<Ratings_Min_Order_By>;
  stddev?: InputMaybe<Ratings_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Ratings_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Ratings_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Ratings_Sum_Order_By>;
  var_pop?: InputMaybe<Ratings_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Ratings_Var_Samp_Order_By>;
  variance?: InputMaybe<Ratings_Variance_Order_By>;
};

/** input type for inserting array relation for remote table "ratings" */
export type Ratings_Arr_Rel_Insert_Input = {
  data: Array<Ratings_Insert_Input>;
  /** upsert condition */
  on_conflict?: InputMaybe<Ratings_On_Conflict>;
};

/** aggregate avg on columns */
export type Ratings_Avg_Fields = {
  rating?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by avg() on columns of table "ratings" */
export type Ratings_Avg_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "ratings". All fields are combined with a logical 'AND'. */
export type Ratings_Bool_Exp = {
  _and?: InputMaybe<Array<Ratings_Bool_Exp>>;
  _not?: InputMaybe<Ratings_Bool_Exp>;
  _or?: InputMaybe<Array<Ratings_Bool_Exp>>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  rating?: InputMaybe<Smallint_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  updated_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  user?: InputMaybe<Users_Bool_Exp>;
  user_id?: InputMaybe<Uuid_Comparison_Exp>;
};

/** unique or primary key constraints on table "ratings" */
export type Ratings_Constraint =
  /** unique or primary key constraint on columns "recipe_id", "user_id" */
  | 'ratings_pkey';

/** input type for incrementing numeric columns in table "ratings" */
export type Ratings_Inc_Input = {
  rating?: InputMaybe<Scalars['smallint']['input']>;
};

/** input type for inserting data into table "ratings" */
export type Ratings_Insert_Input = {
  rating?: InputMaybe<Scalars['smallint']['input']>;
  recipe?: InputMaybe<Recipes_Obj_Rel_Insert_Input>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
};

/** aggregate max on columns */
export type Ratings_Max_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  rating?: Maybe<Scalars['smallint']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  updated_at?: Maybe<Scalars['timestamptz']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by max() on columns of table "ratings" */
export type Ratings_Max_Order_By = {
  created_at?: InputMaybe<Order_By>;
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** aggregate min on columns */
export type Ratings_Min_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  rating?: Maybe<Scalars['smallint']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
  updated_at?: Maybe<Scalars['timestamptz']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by min() on columns of table "ratings" */
export type Ratings_Min_Order_By = {
  created_at?: InputMaybe<Order_By>;
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "ratings" */
export type Ratings_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Ratings>;
};

/** on_conflict condition type for table "ratings" */
export type Ratings_On_Conflict = {
  constraint: Ratings_Constraint;
  update_columns?: Array<Ratings_Update_Column>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};

/** Ordering options when selecting data from "ratings". */
export type Ratings_Order_By = {
  created_at?: InputMaybe<Order_By>;
  rating?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user?: InputMaybe<Users_Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** primary key columns input for table: ratings */
export type Ratings_Pk_Columns_Input = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};

/** select columns of table "ratings" */
export type Ratings_Select_Column =
  /** column name */
  | 'created_at'
  /** column name */
  | 'rating'
  /** column name */
  | 'recipe_id'
  /** column name */
  | 'updated_at'
  /** column name */
  | 'user_id';

/** input type for updating data in table "ratings" */
export type Ratings_Set_Input = {
  rating?: InputMaybe<Scalars['smallint']['input']>;
};

/** aggregate stddev on columns */
export type Ratings_Stddev_Fields = {
  rating?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev() on columns of table "ratings" */
export type Ratings_Stddev_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_pop on columns */
export type Ratings_Stddev_Pop_Fields = {
  rating?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_pop() on columns of table "ratings" */
export type Ratings_Stddev_Pop_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate stddev_samp on columns */
export type Ratings_Stddev_Samp_Fields = {
  rating?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_samp() on columns of table "ratings" */
export type Ratings_Stddev_Samp_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "ratings" */
export type Ratings_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Ratings_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Ratings_Stream_Cursor_Value_Input = {
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  rating?: InputMaybe<Scalars['smallint']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  updated_at?: InputMaybe<Scalars['timestamptz']['input']>;
  user_id?: InputMaybe<Scalars['uuid']['input']>;
};

/** aggregate sum on columns */
export type Ratings_Sum_Fields = {
  rating?: Maybe<Scalars['smallint']['output']>;
  recipe_id?: Maybe<Scalars['Int']['output']>;
};

/** order by sum() on columns of table "ratings" */
export type Ratings_Sum_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** update columns of table "ratings" */
export type Ratings_Update_Column =
  /** column name */
  | 'rating';

export type Ratings_Updates = {
  /** increments the numeric columns with given value of the filtered values */
  _inc?: InputMaybe<Ratings_Inc_Input>;
  /** sets the columns of the filtered rows to the given values */
  _set?: InputMaybe<Ratings_Set_Input>;
  /** filter the rows which have to be updated */
  where: Ratings_Bool_Exp;
};

/** aggregate var_pop on columns */
export type Ratings_Var_Pop_Fields = {
  rating?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_pop() on columns of table "ratings" */
export type Ratings_Var_Pop_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate var_samp on columns */
export type Ratings_Var_Samp_Fields = {
  rating?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by var_samp() on columns of table "ratings" */
export type Ratings_Var_Samp_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** aggregate variance on columns */
export type Ratings_Variance_Fields = {
  rating?: Maybe<Scalars['Float']['output']>;
  recipe_id?: Maybe<Scalars['Float']['output']>;
};

/** order by variance() on columns of table "ratings" */
export type Ratings_Variance_Order_By = {
  rating?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** columns and relationships of "recipe_images" */
export type Recipe_Images = {
  created_at: Scalars['timestamptz']['output'];
  id: Scalars['Int']['output'];
  image_url: Scalars['String']['output'];
  is_featured: Scalars['Boolean']['output'];
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
};

/** order by aggregate values of table "recipe_images" */
export type Recipe_Images_Aggregate_Order_By = {
  avg?: InputMaybe<Recipe_Images_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Recipe_Images_Max_Order_By>;
  min?: InputMaybe<Recipe_Images_Min_Order_By>;
  stddev?: InputMaybe<Recipe_Images_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Recipe_Images_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Recipe_Images_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Recipe_Images_Sum_Order_By>;
  var_pop?: InputMaybe<Recipe_Images_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Recipe_Images_Var_Samp_Order_By>;
  variance?: InputMaybe<Recipe_Images_Variance_Order_By>;
};

/** order by avg() on columns of table "recipe_images" */
export type Recipe_Images_Avg_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "recipe_images". All fields are combined with a logical 'AND'. */
export type Recipe_Images_Bool_Exp = {
  _and?: InputMaybe<Array<Recipe_Images_Bool_Exp>>;
  _not?: InputMaybe<Recipe_Images_Bool_Exp>;
  _or?: InputMaybe<Array<Recipe_Images_Bool_Exp>>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  id?: InputMaybe<Int_Comparison_Exp>;
  image_url?: InputMaybe<String_Comparison_Exp>;
  is_featured?: InputMaybe<Boolean_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
};

/** order by max() on columns of table "recipe_images" */
export type Recipe_Images_Max_Order_By = {
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  image_url?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by min() on columns of table "recipe_images" */
export type Recipe_Images_Min_Order_By = {
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  image_url?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "recipe_images" */
export type Recipe_Images_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Recipe_Images>;
};

/** Ordering options when selecting data from "recipe_images". */
export type Recipe_Images_Order_By = {
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  image_url?: InputMaybe<Order_By>;
  is_featured?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** primary key columns input for table: recipe_images */
export type Recipe_Images_Pk_Columns_Input = {
  id: Scalars['Int']['input'];
};

/** select columns of table "recipe_images" */
export type Recipe_Images_Select_Column =
  /** column name */
  | 'created_at'
  /** column name */
  | 'id'
  /** column name */
  | 'image_url'
  /** column name */
  | 'is_featured'
  /** column name */
  | 'recipe_id';

/** input type for updating data in table "recipe_images" */
export type Recipe_Images_Set_Input = {
  is_featured?: InputMaybe<Scalars['Boolean']['input']>;
};

/** order by stddev() on columns of table "recipe_images" */
export type Recipe_Images_Stddev_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_pop() on columns of table "recipe_images" */
export type Recipe_Images_Stddev_Pop_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_samp() on columns of table "recipe_images" */
export type Recipe_Images_Stddev_Samp_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "recipe_images" */
export type Recipe_Images_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Recipe_Images_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Recipe_Images_Stream_Cursor_Value_Input = {
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  id?: InputMaybe<Scalars['Int']['input']>;
  image_url?: InputMaybe<Scalars['String']['input']>;
  is_featured?: InputMaybe<Scalars['Boolean']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
};

/** order by sum() on columns of table "recipe_images" */
export type Recipe_Images_Sum_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

export type Recipe_Images_Updates = {
  /** sets the columns of the filtered rows to the given values */
  _set?: InputMaybe<Recipe_Images_Set_Input>;
  /** filter the rows which have to be updated */
  where: Recipe_Images_Bool_Exp;
};

/** order by var_pop() on columns of table "recipe_images" */
export type Recipe_Images_Var_Pop_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by var_samp() on columns of table "recipe_images" */
export type Recipe_Images_Var_Samp_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by variance() on columns of table "recipe_images" */
export type Recipe_Images_Variance_Order_By = {
  id?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** columns and relationships of "recipe_ingredients" */
export type Recipe_Ingredients = {
  id: Scalars['Int']['output'];
  name: Scalars['String']['output'];
  note?: Maybe<Scalars['String']['output']>;
  position: Scalars['Int']['output'];
  quantity?: Maybe<Scalars['numeric']['output']>;
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
  unit?: Maybe<Scalars['String']['output']>;
};

/** order by aggregate values of table "recipe_ingredients" */
export type Recipe_Ingredients_Aggregate_Order_By = {
  avg?: InputMaybe<Recipe_Ingredients_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Recipe_Ingredients_Max_Order_By>;
  min?: InputMaybe<Recipe_Ingredients_Min_Order_By>;
  stddev?: InputMaybe<Recipe_Ingredients_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Recipe_Ingredients_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Recipe_Ingredients_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Recipe_Ingredients_Sum_Order_By>;
  var_pop?: InputMaybe<Recipe_Ingredients_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Recipe_Ingredients_Var_Samp_Order_By>;
  variance?: InputMaybe<Recipe_Ingredients_Variance_Order_By>;
};

/** input type for inserting array relation for remote table "recipe_ingredients" */
export type Recipe_Ingredients_Arr_Rel_Insert_Input = {
  data: Array<Recipe_Ingredients_Insert_Input>;
  /** upsert condition */
  on_conflict?: InputMaybe<Recipe_Ingredients_On_Conflict>;
};

/** order by avg() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Avg_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "recipe_ingredients". All fields are combined with a logical 'AND'. */
export type Recipe_Ingredients_Bool_Exp = {
  _and?: InputMaybe<Array<Recipe_Ingredients_Bool_Exp>>;
  _not?: InputMaybe<Recipe_Ingredients_Bool_Exp>;
  _or?: InputMaybe<Array<Recipe_Ingredients_Bool_Exp>>;
  id?: InputMaybe<Int_Comparison_Exp>;
  name?: InputMaybe<String_Comparison_Exp>;
  note?: InputMaybe<String_Comparison_Exp>;
  position?: InputMaybe<Int_Comparison_Exp>;
  quantity?: InputMaybe<Numeric_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  unit?: InputMaybe<String_Comparison_Exp>;
};

/** unique or primary key constraints on table "recipe_ingredients" */
export type Recipe_Ingredients_Constraint =
  /** unique or primary key constraint on columns "id" */
  | 'recipe_ingredients_pkey'
  /** unique or primary key constraint on columns "recipe_id", "position" */
  | 'recipe_ingredients_position_key';

/** input type for incrementing numeric columns in table "recipe_ingredients" */
export type Recipe_Ingredients_Inc_Input = {
  position?: InputMaybe<Scalars['Int']['input']>;
  quantity?: InputMaybe<Scalars['numeric']['input']>;
};

/** input type for inserting data into table "recipe_ingredients" */
export type Recipe_Ingredients_Insert_Input = {
  name?: InputMaybe<Scalars['String']['input']>;
  note?: InputMaybe<Scalars['String']['input']>;
  position?: InputMaybe<Scalars['Int']['input']>;
  quantity?: InputMaybe<Scalars['numeric']['input']>;
  recipe?: InputMaybe<Recipes_Obj_Rel_Insert_Input>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  unit?: InputMaybe<Scalars['String']['input']>;
};

/** order by max() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Max_Order_By = {
  id?: InputMaybe<Order_By>;
  name?: InputMaybe<Order_By>;
  note?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  unit?: InputMaybe<Order_By>;
};

/** order by min() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Min_Order_By = {
  id?: InputMaybe<Order_By>;
  name?: InputMaybe<Order_By>;
  note?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  unit?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "recipe_ingredients" */
export type Recipe_Ingredients_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Recipe_Ingredients>;
};

/** on_conflict condition type for table "recipe_ingredients" */
export type Recipe_Ingredients_On_Conflict = {
  constraint: Recipe_Ingredients_Constraint;
  update_columns?: Array<Recipe_Ingredients_Update_Column>;
  where?: InputMaybe<Recipe_Ingredients_Bool_Exp>;
};

/** Ordering options when selecting data from "recipe_ingredients". */
export type Recipe_Ingredients_Order_By = {
  id?: InputMaybe<Order_By>;
  name?: InputMaybe<Order_By>;
  note?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  unit?: InputMaybe<Order_By>;
};

/** primary key columns input for table: recipe_ingredients */
export type Recipe_Ingredients_Pk_Columns_Input = {
  id: Scalars['Int']['input'];
};

/** select columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Select_Column =
  /** column name */
  | 'id'
  /** column name */
  | 'name'
  /** column name */
  | 'note'
  /** column name */
  | 'position'
  /** column name */
  | 'quantity'
  /** column name */
  | 'recipe_id'
  /** column name */
  | 'unit';

/** input type for updating data in table "recipe_ingredients" */
export type Recipe_Ingredients_Set_Input = {
  name?: InputMaybe<Scalars['String']['input']>;
  note?: InputMaybe<Scalars['String']['input']>;
  position?: InputMaybe<Scalars['Int']['input']>;
  quantity?: InputMaybe<Scalars['numeric']['input']>;
  unit?: InputMaybe<Scalars['String']['input']>;
};

/** order by stddev() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Stddev_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_pop() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Stddev_Pop_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_samp() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Stddev_Samp_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "recipe_ingredients" */
export type Recipe_Ingredients_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Recipe_Ingredients_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Recipe_Ingredients_Stream_Cursor_Value_Input = {
  id?: InputMaybe<Scalars['Int']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
  note?: InputMaybe<Scalars['String']['input']>;
  position?: InputMaybe<Scalars['Int']['input']>;
  quantity?: InputMaybe<Scalars['numeric']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  unit?: InputMaybe<Scalars['String']['input']>;
};

/** order by sum() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Sum_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** update columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Update_Column =
  /** column name */
  | 'name'
  /** column name */
  | 'note'
  /** column name */
  | 'position'
  /** column name */
  | 'quantity'
  /** column name */
  | 'unit';

export type Recipe_Ingredients_Updates = {
  /** increments the numeric columns with given value of the filtered values */
  _inc?: InputMaybe<Recipe_Ingredients_Inc_Input>;
  /** sets the columns of the filtered rows to the given values */
  _set?: InputMaybe<Recipe_Ingredients_Set_Input>;
  /** filter the rows which have to be updated */
  where: Recipe_Ingredients_Bool_Exp;
};

/** order by var_pop() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Var_Pop_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by var_samp() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Var_Samp_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by variance() on columns of table "recipe_ingredients" */
export type Recipe_Ingredients_Variance_Order_By = {
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  quantity?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** columns and relationships of "recipe_steps" */
export type Recipe_Steps = {
  duration_minutes?: Maybe<Scalars['Int']['output']>;
  id: Scalars['Int']['output'];
  instruction: Scalars['String']['output'];
  position: Scalars['Int']['output'];
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
};

/** order by aggregate values of table "recipe_steps" */
export type Recipe_Steps_Aggregate_Order_By = {
  avg?: InputMaybe<Recipe_Steps_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Recipe_Steps_Max_Order_By>;
  min?: InputMaybe<Recipe_Steps_Min_Order_By>;
  stddev?: InputMaybe<Recipe_Steps_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Recipe_Steps_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Recipe_Steps_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Recipe_Steps_Sum_Order_By>;
  var_pop?: InputMaybe<Recipe_Steps_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Recipe_Steps_Var_Samp_Order_By>;
  variance?: InputMaybe<Recipe_Steps_Variance_Order_By>;
};

/** input type for inserting array relation for remote table "recipe_steps" */
export type Recipe_Steps_Arr_Rel_Insert_Input = {
  data: Array<Recipe_Steps_Insert_Input>;
  /** upsert condition */
  on_conflict?: InputMaybe<Recipe_Steps_On_Conflict>;
};

/** order by avg() on columns of table "recipe_steps" */
export type Recipe_Steps_Avg_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "recipe_steps". All fields are combined with a logical 'AND'. */
export type Recipe_Steps_Bool_Exp = {
  _and?: InputMaybe<Array<Recipe_Steps_Bool_Exp>>;
  _not?: InputMaybe<Recipe_Steps_Bool_Exp>;
  _or?: InputMaybe<Array<Recipe_Steps_Bool_Exp>>;
  duration_minutes?: InputMaybe<Int_Comparison_Exp>;
  id?: InputMaybe<Int_Comparison_Exp>;
  instruction?: InputMaybe<String_Comparison_Exp>;
  position?: InputMaybe<Int_Comparison_Exp>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
};

/** unique or primary key constraints on table "recipe_steps" */
export type Recipe_Steps_Constraint =
  /** unique or primary key constraint on columns "id" */
  | 'recipe_steps_pkey'
  /** unique or primary key constraint on columns "recipe_id", "position" */
  | 'recipe_steps_position_key';

/** input type for incrementing numeric columns in table "recipe_steps" */
export type Recipe_Steps_Inc_Input = {
  duration_minutes?: InputMaybe<Scalars['Int']['input']>;
  position?: InputMaybe<Scalars['Int']['input']>;
};

/** input type for inserting data into table "recipe_steps" */
export type Recipe_Steps_Insert_Input = {
  duration_minutes?: InputMaybe<Scalars['Int']['input']>;
  instruction?: InputMaybe<Scalars['String']['input']>;
  position?: InputMaybe<Scalars['Int']['input']>;
  recipe?: InputMaybe<Recipes_Obj_Rel_Insert_Input>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
};

/** order by max() on columns of table "recipe_steps" */
export type Recipe_Steps_Max_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  instruction?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by min() on columns of table "recipe_steps" */
export type Recipe_Steps_Min_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  instruction?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "recipe_steps" */
export type Recipe_Steps_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Recipe_Steps>;
};

/** on_conflict condition type for table "recipe_steps" */
export type Recipe_Steps_On_Conflict = {
  constraint: Recipe_Steps_Constraint;
  update_columns?: Array<Recipe_Steps_Update_Column>;
  where?: InputMaybe<Recipe_Steps_Bool_Exp>;
};

/** Ordering options when selecting data from "recipe_steps". */
export type Recipe_Steps_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  instruction?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** primary key columns input for table: recipe_steps */
export type Recipe_Steps_Pk_Columns_Input = {
  id: Scalars['Int']['input'];
};

/** select columns of table "recipe_steps" */
export type Recipe_Steps_Select_Column =
  /** column name */
  | 'duration_minutes'
  /** column name */
  | 'id'
  /** column name */
  | 'instruction'
  /** column name */
  | 'position'
  /** column name */
  | 'recipe_id';

/** input type for updating data in table "recipe_steps" */
export type Recipe_Steps_Set_Input = {
  duration_minutes?: InputMaybe<Scalars['Int']['input']>;
  instruction?: InputMaybe<Scalars['String']['input']>;
  position?: InputMaybe<Scalars['Int']['input']>;
};

/** order by stddev() on columns of table "recipe_steps" */
export type Recipe_Steps_Stddev_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_pop() on columns of table "recipe_steps" */
export type Recipe_Steps_Stddev_Pop_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_samp() on columns of table "recipe_steps" */
export type Recipe_Steps_Stddev_Samp_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "recipe_steps" */
export type Recipe_Steps_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Recipe_Steps_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Recipe_Steps_Stream_Cursor_Value_Input = {
  duration_minutes?: InputMaybe<Scalars['Int']['input']>;
  id?: InputMaybe<Scalars['Int']['input']>;
  instruction?: InputMaybe<Scalars['String']['input']>;
  position?: InputMaybe<Scalars['Int']['input']>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
};

/** order by sum() on columns of table "recipe_steps" */
export type Recipe_Steps_Sum_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** update columns of table "recipe_steps" */
export type Recipe_Steps_Update_Column =
  /** column name */
  | 'duration_minutes'
  /** column name */
  | 'instruction'
  /** column name */
  | 'position';

export type Recipe_Steps_Updates = {
  /** increments the numeric columns with given value of the filtered values */
  _inc?: InputMaybe<Recipe_Steps_Inc_Input>;
  /** sets the columns of the filtered rows to the given values */
  _set?: InputMaybe<Recipe_Steps_Set_Input>;
  /** filter the rows which have to be updated */
  where: Recipe_Steps_Bool_Exp;
};

/** order by var_pop() on columns of table "recipe_steps" */
export type Recipe_Steps_Var_Pop_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by var_samp() on columns of table "recipe_steps" */
export type Recipe_Steps_Var_Samp_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** order by variance() on columns of table "recipe_steps" */
export type Recipe_Steps_Variance_Order_By = {
  duration_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  position?: InputMaybe<Order_By>;
  recipe_id?: InputMaybe<Order_By>;
};

/** columns and relationships of "recipe_tags" */
export type Recipe_Tags = {
  /** An object relationship */
  recipe: Recipes;
  recipe_id: Scalars['Int']['output'];
  tag: Scalars['String']['output'];
};

/** order by aggregate values of table "recipe_tags" */
export type Recipe_Tags_Aggregate_Order_By = {
  avg?: InputMaybe<Recipe_Tags_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Recipe_Tags_Max_Order_By>;
  min?: InputMaybe<Recipe_Tags_Min_Order_By>;
  stddev?: InputMaybe<Recipe_Tags_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Recipe_Tags_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Recipe_Tags_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Recipe_Tags_Sum_Order_By>;
  var_pop?: InputMaybe<Recipe_Tags_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Recipe_Tags_Var_Samp_Order_By>;
  variance?: InputMaybe<Recipe_Tags_Variance_Order_By>;
};

/** input type for inserting array relation for remote table "recipe_tags" */
export type Recipe_Tags_Arr_Rel_Insert_Input = {
  data: Array<Recipe_Tags_Insert_Input>;
  /** upsert condition */
  on_conflict?: InputMaybe<Recipe_Tags_On_Conflict>;
};

/** order by avg() on columns of table "recipe_tags" */
export type Recipe_Tags_Avg_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "recipe_tags". All fields are combined with a logical 'AND'. */
export type Recipe_Tags_Bool_Exp = {
  _and?: InputMaybe<Array<Recipe_Tags_Bool_Exp>>;
  _not?: InputMaybe<Recipe_Tags_Bool_Exp>;
  _or?: InputMaybe<Array<Recipe_Tags_Bool_Exp>>;
  recipe?: InputMaybe<Recipes_Bool_Exp>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  tag?: InputMaybe<String_Comparison_Exp>;
};

/** unique or primary key constraints on table "recipe_tags" */
export type Recipe_Tags_Constraint =
  /** unique or primary key constraint on columns "recipe_id", "tag" */
  | 'recipe_tags_pkey';

/** input type for inserting data into table "recipe_tags" */
export type Recipe_Tags_Insert_Input = {
  recipe?: InputMaybe<Recipes_Obj_Rel_Insert_Input>;
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  tag?: InputMaybe<Scalars['String']['input']>;
};

/** order by max() on columns of table "recipe_tags" */
export type Recipe_Tags_Max_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
  tag?: InputMaybe<Order_By>;
};

/** order by min() on columns of table "recipe_tags" */
export type Recipe_Tags_Min_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
  tag?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "recipe_tags" */
export type Recipe_Tags_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Recipe_Tags>;
};

/** on_conflict condition type for table "recipe_tags" */
export type Recipe_Tags_On_Conflict = {
  constraint: Recipe_Tags_Constraint;
  update_columns?: Array<Recipe_Tags_Update_Column>;
  where?: InputMaybe<Recipe_Tags_Bool_Exp>;
};

/** Ordering options when selecting data from "recipe_tags". */
export type Recipe_Tags_Order_By = {
  recipe?: InputMaybe<Recipes_Order_By>;
  recipe_id?: InputMaybe<Order_By>;
  tag?: InputMaybe<Order_By>;
};

/** select columns of table "recipe_tags" */
export type Recipe_Tags_Select_Column =
  /** column name */
  | 'recipe_id'
  /** column name */
  | 'tag';

/** order by stddev() on columns of table "recipe_tags" */
export type Recipe_Tags_Stddev_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_pop() on columns of table "recipe_tags" */
export type Recipe_Tags_Stddev_Pop_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** order by stddev_samp() on columns of table "recipe_tags" */
export type Recipe_Tags_Stddev_Samp_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "recipe_tags" */
export type Recipe_Tags_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Recipe_Tags_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Recipe_Tags_Stream_Cursor_Value_Input = {
  recipe_id?: InputMaybe<Scalars['Int']['input']>;
  tag?: InputMaybe<Scalars['String']['input']>;
};

/** order by sum() on columns of table "recipe_tags" */
export type Recipe_Tags_Sum_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** placeholder for update columns of table "recipe_tags" (current role has no relevant permissions) */
export type Recipe_Tags_Update_Column =
  /** placeholder (do not use) */
  | '_PLACEHOLDER';

/** order by var_pop() on columns of table "recipe_tags" */
export type Recipe_Tags_Var_Pop_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** order by var_samp() on columns of table "recipe_tags" */
export type Recipe_Tags_Var_Samp_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** order by variance() on columns of table "recipe_tags" */
export type Recipe_Tags_Variance_Order_By = {
  recipe_id?: InputMaybe<Order_By>;
};

/** columns and relationships of "recipes" */
export type Recipes = {
  /** An object relationship */
  author: Users;
  /** An array relationship */
  bookmarks: Array<Bookmarks>;
  /** An aggregate relationship */
  bookmarks_aggregate: Bookmarks_Aggregate;
  calories?: Maybe<Scalars['Int']['output']>;
  /** An object relationship */
  category?: Maybe<Categories>;
  category_id?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  /** An array relationship */
  comments: Array<Comments>;
  /** An aggregate relationship */
  comments_aggregate: Comments_Aggregate;
  cook_minutes: Scalars['Int']['output'];
  created_at: Scalars['timestamptz']['output'];
  description: Scalars['String']['output'];
  difficulty: Scalars['String']['output'];
  /** A computed field, executes function "recipe_featured_image_url" */
  featured_image_url?: Maybe<Scalars['String']['output']>;
  id: Scalars['Int']['output'];
  /** A computed field, executes function "recipe_is_bookmarked_by_me" */
  is_bookmarked_by_me?: Maybe<Scalars['Boolean']['output']>;
  /** A computed field, executes function "recipe_is_liked_by_me" */
  is_liked_by_me?: Maybe<Scalars['Boolean']['output']>;
  /** A computed field, executes function "recipe_is_unlocked" */
  is_unlocked?: Maybe<Scalars['Boolean']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** An array relationship */
  likes: Array<Likes>;
  /** An aggregate relationship */
  likes_aggregate: Likes_Aggregate;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes: Scalars['Int']['output'];
  price?: Maybe<Scalars['numeric']['output']>;
  /** An array relationship */
  purchases: Array<Purchases>;
  rating_average?: Maybe<Scalars['numeric']['output']>;
  rating_count: Scalars['Int']['output'];
  /** An array relationship */
  ratings: Array<Ratings>;
  /** An aggregate relationship */
  ratings_aggregate: Ratings_Aggregate;
  /** An array relationship */
  recipe_images: Array<Recipe_Images>;
  /** An array relationship */
  recipe_ingredients: Array<Recipe_Ingredients>;
  /** An array relationship */
  recipe_steps: Array<Recipe_Steps>;
  /** An array relationship */
  recipe_tags: Array<Recipe_Tags>;
  servings: Scalars['Int']['output'];
  title: Scalars['String']['output'];
  total_minutes?: Maybe<Scalars['Int']['output']>;
  updated_at: Scalars['timestamptz']['output'];
  user_id: Scalars['uuid']['output'];
};


/** columns and relationships of "recipes" */
export type RecipesBookmarksArgs = {
  distinct_on?: InputMaybe<Array<Bookmarks_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Bookmarks_Order_By>>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesBookmarks_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Bookmarks_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Bookmarks_Order_By>>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesCommentsArgs = {
  distinct_on?: InputMaybe<Array<Comments_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Comments_Order_By>>;
  where?: InputMaybe<Comments_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesComments_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Comments_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Comments_Order_By>>;
  where?: InputMaybe<Comments_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesLikesArgs = {
  distinct_on?: InputMaybe<Array<Likes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Likes_Order_By>>;
  where?: InputMaybe<Likes_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesLikes_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Likes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Likes_Order_By>>;
  where?: InputMaybe<Likes_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesPurchasesArgs = {
  distinct_on?: InputMaybe<Array<Purchases_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Purchases_Order_By>>;
  where?: InputMaybe<Purchases_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesRatingsArgs = {
  distinct_on?: InputMaybe<Array<Ratings_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Ratings_Order_By>>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesRatings_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Ratings_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Ratings_Order_By>>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesRecipe_ImagesArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Images_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Images_Order_By>>;
  where?: InputMaybe<Recipe_Images_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesRecipe_IngredientsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Ingredients_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Ingredients_Order_By>>;
  where?: InputMaybe<Recipe_Ingredients_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesRecipe_StepsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Steps_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Steps_Order_By>>;
  where?: InputMaybe<Recipe_Steps_Bool_Exp>;
};


/** columns and relationships of "recipes" */
export type RecipesRecipe_TagsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Tags_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Tags_Order_By>>;
  where?: InputMaybe<Recipe_Tags_Bool_Exp>;
};

/** aggregated selection of "recipes" */
export type Recipes_Aggregate = {
  aggregate?: Maybe<Recipes_Aggregate_Fields>;
  nodes: Array<Recipes>;
};

export type Recipes_Aggregate_Bool_Exp = {
  count?: InputMaybe<Recipes_Aggregate_Bool_Exp_Count>;
};

export type Recipes_Aggregate_Bool_Exp_Count = {
  arguments?: InputMaybe<Array<Recipes_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
  filter?: InputMaybe<Recipes_Bool_Exp>;
  predicate: Int_Comparison_Exp;
};

/** aggregate fields of "recipes" */
export type Recipes_Aggregate_Fields = {
  avg?: Maybe<Recipes_Avg_Fields>;
  count: Scalars['Int']['output'];
  max?: Maybe<Recipes_Max_Fields>;
  min?: Maybe<Recipes_Min_Fields>;
  stddev?: Maybe<Recipes_Stddev_Fields>;
  stddev_pop?: Maybe<Recipes_Stddev_Pop_Fields>;
  stddev_samp?: Maybe<Recipes_Stddev_Samp_Fields>;
  sum?: Maybe<Recipes_Sum_Fields>;
  var_pop?: Maybe<Recipes_Var_Pop_Fields>;
  var_samp?: Maybe<Recipes_Var_Samp_Fields>;
  variance?: Maybe<Recipes_Variance_Fields>;
};


/** aggregate fields of "recipes" */
export type Recipes_Aggregate_FieldsCountArgs = {
  columns?: InputMaybe<Array<Recipes_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
};

/** order by aggregate values of table "recipes" */
export type Recipes_Aggregate_Order_By = {
  avg?: InputMaybe<Recipes_Avg_Order_By>;
  count?: InputMaybe<Order_By>;
  max?: InputMaybe<Recipes_Max_Order_By>;
  min?: InputMaybe<Recipes_Min_Order_By>;
  stddev?: InputMaybe<Recipes_Stddev_Order_By>;
  stddev_pop?: InputMaybe<Recipes_Stddev_Pop_Order_By>;
  stddev_samp?: InputMaybe<Recipes_Stddev_Samp_Order_By>;
  sum?: InputMaybe<Recipes_Sum_Order_By>;
  var_pop?: InputMaybe<Recipes_Var_Pop_Order_By>;
  var_samp?: InputMaybe<Recipes_Var_Samp_Order_By>;
  variance?: InputMaybe<Recipes_Variance_Order_By>;
};

/** aggregate avg on columns */
export type Recipes_Avg_Fields = {
  calories?: Maybe<Scalars['Float']['output']>;
  category_id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Float']['output']>;
  id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Float']['output']>;
  price?: Maybe<Scalars['Float']['output']>;
  rating_average?: Maybe<Scalars['Float']['output']>;
  rating_count?: Maybe<Scalars['Float']['output']>;
  servings?: Maybe<Scalars['Float']['output']>;
  total_minutes?: Maybe<Scalars['Float']['output']>;
};

/** order by avg() on columns of table "recipes" */
export type Recipes_Avg_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

/** Boolean expression to filter rows from the table "recipes". All fields are combined with a logical 'AND'. */
export type Recipes_Bool_Exp = {
  _and?: InputMaybe<Array<Recipes_Bool_Exp>>;
  _not?: InputMaybe<Recipes_Bool_Exp>;
  _or?: InputMaybe<Array<Recipes_Bool_Exp>>;
  author?: InputMaybe<Users_Bool_Exp>;
  bookmarks?: InputMaybe<Bookmarks_Bool_Exp>;
  bookmarks_aggregate?: InputMaybe<Bookmarks_Aggregate_Bool_Exp>;
  calories?: InputMaybe<Int_Comparison_Exp>;
  category?: InputMaybe<Categories_Bool_Exp>;
  category_id?: InputMaybe<Int_Comparison_Exp>;
  comment_count?: InputMaybe<Int_Comparison_Exp>;
  comments?: InputMaybe<Comments_Bool_Exp>;
  comments_aggregate?: InputMaybe<Comments_Aggregate_Bool_Exp>;
  cook_minutes?: InputMaybe<Int_Comparison_Exp>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  description?: InputMaybe<String_Comparison_Exp>;
  difficulty?: InputMaybe<String_Comparison_Exp>;
  featured_image_url?: InputMaybe<String_Comparison_Exp>;
  id?: InputMaybe<Int_Comparison_Exp>;
  is_bookmarked_by_me?: InputMaybe<Boolean_Comparison_Exp>;
  is_liked_by_me?: InputMaybe<Boolean_Comparison_Exp>;
  is_unlocked?: InputMaybe<Boolean_Comparison_Exp>;
  like_count?: InputMaybe<Int_Comparison_Exp>;
  likes?: InputMaybe<Likes_Bool_Exp>;
  likes_aggregate?: InputMaybe<Likes_Aggregate_Bool_Exp>;
  my_rating?: InputMaybe<Smallint_Comparison_Exp>;
  prep_minutes?: InputMaybe<Int_Comparison_Exp>;
  price?: InputMaybe<Numeric_Comparison_Exp>;
  purchases?: InputMaybe<Purchases_Bool_Exp>;
  rating_average?: InputMaybe<Numeric_Comparison_Exp>;
  rating_count?: InputMaybe<Int_Comparison_Exp>;
  ratings?: InputMaybe<Ratings_Bool_Exp>;
  ratings_aggregate?: InputMaybe<Ratings_Aggregate_Bool_Exp>;
  recipe_images?: InputMaybe<Recipe_Images_Bool_Exp>;
  recipe_ingredients?: InputMaybe<Recipe_Ingredients_Bool_Exp>;
  recipe_steps?: InputMaybe<Recipe_Steps_Bool_Exp>;
  recipe_tags?: InputMaybe<Recipe_Tags_Bool_Exp>;
  servings?: InputMaybe<Int_Comparison_Exp>;
  title?: InputMaybe<String_Comparison_Exp>;
  total_minutes?: InputMaybe<Int_Comparison_Exp>;
  updated_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  user_id?: InputMaybe<Uuid_Comparison_Exp>;
};

/** unique or primary key constraints on table "recipes" */
export type Recipes_Constraint =
  /** unique or primary key constraint on columns "id" */
  | 'recipes_pkey';

/** input type for incrementing numeric columns in table "recipes" */
export type Recipes_Inc_Input = {
  calories?: InputMaybe<Scalars['Int']['input']>;
  category_id?: InputMaybe<Scalars['Int']['input']>;
  cook_minutes?: InputMaybe<Scalars['Int']['input']>;
  prep_minutes?: InputMaybe<Scalars['Int']['input']>;
  price?: InputMaybe<Scalars['numeric']['input']>;
  servings?: InputMaybe<Scalars['Int']['input']>;
};

/** input type for inserting data into table "recipes" */
export type Recipes_Insert_Input = {
  bookmarks?: InputMaybe<Bookmarks_Arr_Rel_Insert_Input>;
  calories?: InputMaybe<Scalars['Int']['input']>;
  category_id?: InputMaybe<Scalars['Int']['input']>;
  comments?: InputMaybe<Comments_Arr_Rel_Insert_Input>;
  cook_minutes?: InputMaybe<Scalars['Int']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  difficulty?: InputMaybe<Scalars['String']['input']>;
  likes?: InputMaybe<Likes_Arr_Rel_Insert_Input>;
  prep_minutes?: InputMaybe<Scalars['Int']['input']>;
  price?: InputMaybe<Scalars['numeric']['input']>;
  ratings?: InputMaybe<Ratings_Arr_Rel_Insert_Input>;
  recipe_ingredients?: InputMaybe<Recipe_Ingredients_Arr_Rel_Insert_Input>;
  recipe_steps?: InputMaybe<Recipe_Steps_Arr_Rel_Insert_Input>;
  recipe_tags?: InputMaybe<Recipe_Tags_Arr_Rel_Insert_Input>;
  servings?: InputMaybe<Scalars['Int']['input']>;
  title?: InputMaybe<Scalars['String']['input']>;
};

/** aggregate max on columns */
export type Recipes_Max_Fields = {
  calories?: Maybe<Scalars['Int']['output']>;
  category_id?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Int']['output']>;
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  difficulty?: Maybe<Scalars['String']['output']>;
  /** A computed field, executes function "recipe_featured_image_url" */
  featured_image_url?: Maybe<Scalars['String']['output']>;
  id?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Int']['output']>;
  price?: Maybe<Scalars['numeric']['output']>;
  rating_average?: Maybe<Scalars['numeric']['output']>;
  rating_count?: Maybe<Scalars['Int']['output']>;
  servings?: Maybe<Scalars['Int']['output']>;
  title?: Maybe<Scalars['String']['output']>;
  total_minutes?: Maybe<Scalars['Int']['output']>;
  updated_at?: Maybe<Scalars['timestamptz']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by max() on columns of table "recipes" */
export type Recipes_Max_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  description?: InputMaybe<Order_By>;
  difficulty?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  title?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** aggregate min on columns */
export type Recipes_Min_Fields = {
  calories?: Maybe<Scalars['Int']['output']>;
  category_id?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Int']['output']>;
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  description?: Maybe<Scalars['String']['output']>;
  difficulty?: Maybe<Scalars['String']['output']>;
  /** A computed field, executes function "recipe_featured_image_url" */
  featured_image_url?: Maybe<Scalars['String']['output']>;
  id?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Int']['output']>;
  price?: Maybe<Scalars['numeric']['output']>;
  rating_average?: Maybe<Scalars['numeric']['output']>;
  rating_count?: Maybe<Scalars['Int']['output']>;
  servings?: Maybe<Scalars['Int']['output']>;
  title?: Maybe<Scalars['String']['output']>;
  total_minutes?: Maybe<Scalars['Int']['output']>;
  updated_at?: Maybe<Scalars['timestamptz']['output']>;
  user_id?: Maybe<Scalars['uuid']['output']>;
};

/** order by min() on columns of table "recipes" */
export type Recipes_Min_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  description?: InputMaybe<Order_By>;
  difficulty?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  title?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** response of any mutation on the table "recipes" */
export type Recipes_Mutation_Response = {
  /** number of rows affected by the mutation */
  affected_rows: Scalars['Int']['output'];
  /** data from the rows affected by the mutation */
  returning: Array<Recipes>;
};

/** input type for inserting object relation for remote table "recipes" */
export type Recipes_Obj_Rel_Insert_Input = {
  data: Recipes_Insert_Input;
  /** upsert condition */
  on_conflict?: InputMaybe<Recipes_On_Conflict>;
};

/** on_conflict condition type for table "recipes" */
export type Recipes_On_Conflict = {
  constraint: Recipes_Constraint;
  update_columns?: Array<Recipes_Update_Column>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};

/** Ordering options when selecting data from "recipes". */
export type Recipes_Order_By = {
  author?: InputMaybe<Users_Order_By>;
  bookmarks_aggregate?: InputMaybe<Bookmarks_Aggregate_Order_By>;
  calories?: InputMaybe<Order_By>;
  category?: InputMaybe<Categories_Order_By>;
  category_id?: InputMaybe<Order_By>;
  comment_count?: InputMaybe<Order_By>;
  comments_aggregate?: InputMaybe<Comments_Aggregate_Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  created_at?: InputMaybe<Order_By>;
  description?: InputMaybe<Order_By>;
  difficulty?: InputMaybe<Order_By>;
  featured_image_url?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  is_bookmarked_by_me?: InputMaybe<Order_By>;
  is_liked_by_me?: InputMaybe<Order_By>;
  is_unlocked?: InputMaybe<Order_By>;
  like_count?: InputMaybe<Order_By>;
  likes_aggregate?: InputMaybe<Likes_Aggregate_Order_By>;
  my_rating?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  purchases_aggregate?: InputMaybe<Purchases_Aggregate_Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  ratings_aggregate?: InputMaybe<Ratings_Aggregate_Order_By>;
  recipe_images_aggregate?: InputMaybe<Recipe_Images_Aggregate_Order_By>;
  recipe_ingredients_aggregate?: InputMaybe<Recipe_Ingredients_Aggregate_Order_By>;
  recipe_steps_aggregate?: InputMaybe<Recipe_Steps_Aggregate_Order_By>;
  recipe_tags_aggregate?: InputMaybe<Recipe_Tags_Aggregate_Order_By>;
  servings?: InputMaybe<Order_By>;
  title?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
  updated_at?: InputMaybe<Order_By>;
  user_id?: InputMaybe<Order_By>;
};

/** primary key columns input for table: recipes */
export type Recipes_Pk_Columns_Input = {
  id: Scalars['Int']['input'];
};

/** select columns of table "recipes" */
export type Recipes_Select_Column =
  /** column name */
  | 'calories'
  /** column name */
  | 'category_id'
  /** column name */
  | 'cook_minutes'
  /** column name */
  | 'created_at'
  /** column name */
  | 'description'
  /** column name */
  | 'difficulty'
  /** column name */
  | 'id'
  /** column name */
  | 'prep_minutes'
  /** column name */
  | 'price'
  /** column name */
  | 'rating_average'
  /** column name */
  | 'rating_count'
  /** column name */
  | 'servings'
  /** column name */
  | 'title'
  /** column name */
  | 'total_minutes'
  /** column name */
  | 'updated_at'
  /** column name */
  | 'user_id';

/** input type for updating data in table "recipes" */
export type Recipes_Set_Input = {
  calories?: InputMaybe<Scalars['Int']['input']>;
  category_id?: InputMaybe<Scalars['Int']['input']>;
  cook_minutes?: InputMaybe<Scalars['Int']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  difficulty?: InputMaybe<Scalars['String']['input']>;
  prep_minutes?: InputMaybe<Scalars['Int']['input']>;
  price?: InputMaybe<Scalars['numeric']['input']>;
  servings?: InputMaybe<Scalars['Int']['input']>;
  title?: InputMaybe<Scalars['String']['input']>;
};

/** aggregate stddev on columns */
export type Recipes_Stddev_Fields = {
  calories?: Maybe<Scalars['Float']['output']>;
  category_id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Float']['output']>;
  id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Float']['output']>;
  price?: Maybe<Scalars['Float']['output']>;
  rating_average?: Maybe<Scalars['Float']['output']>;
  rating_count?: Maybe<Scalars['Float']['output']>;
  servings?: Maybe<Scalars['Float']['output']>;
  total_minutes?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev() on columns of table "recipes" */
export type Recipes_Stddev_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

/** aggregate stddev_pop on columns */
export type Recipes_Stddev_Pop_Fields = {
  calories?: Maybe<Scalars['Float']['output']>;
  category_id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Float']['output']>;
  id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Float']['output']>;
  price?: Maybe<Scalars['Float']['output']>;
  rating_average?: Maybe<Scalars['Float']['output']>;
  rating_count?: Maybe<Scalars['Float']['output']>;
  servings?: Maybe<Scalars['Float']['output']>;
  total_minutes?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_pop() on columns of table "recipes" */
export type Recipes_Stddev_Pop_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

/** aggregate stddev_samp on columns */
export type Recipes_Stddev_Samp_Fields = {
  calories?: Maybe<Scalars['Float']['output']>;
  category_id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Float']['output']>;
  id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Float']['output']>;
  price?: Maybe<Scalars['Float']['output']>;
  rating_average?: Maybe<Scalars['Float']['output']>;
  rating_count?: Maybe<Scalars['Float']['output']>;
  servings?: Maybe<Scalars['Float']['output']>;
  total_minutes?: Maybe<Scalars['Float']['output']>;
};

/** order by stddev_samp() on columns of table "recipes" */
export type Recipes_Stddev_Samp_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

/** Streaming cursor of the table "recipes" */
export type Recipes_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Recipes_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Recipes_Stream_Cursor_Value_Input = {
  calories?: InputMaybe<Scalars['Int']['input']>;
  category_id?: InputMaybe<Scalars['Int']['input']>;
  cook_minutes?: InputMaybe<Scalars['Int']['input']>;
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  description?: InputMaybe<Scalars['String']['input']>;
  difficulty?: InputMaybe<Scalars['String']['input']>;
  id?: InputMaybe<Scalars['Int']['input']>;
  prep_minutes?: InputMaybe<Scalars['Int']['input']>;
  price?: InputMaybe<Scalars['numeric']['input']>;
  rating_average?: InputMaybe<Scalars['numeric']['input']>;
  rating_count?: InputMaybe<Scalars['Int']['input']>;
  servings?: InputMaybe<Scalars['Int']['input']>;
  title?: InputMaybe<Scalars['String']['input']>;
  total_minutes?: InputMaybe<Scalars['Int']['input']>;
  updated_at?: InputMaybe<Scalars['timestamptz']['input']>;
  user_id?: InputMaybe<Scalars['uuid']['input']>;
};

/** aggregate sum on columns */
export type Recipes_Sum_Fields = {
  calories?: Maybe<Scalars['Int']['output']>;
  category_id?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Int']['output']>;
  id?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Int']['output']>;
  price?: Maybe<Scalars['numeric']['output']>;
  rating_average?: Maybe<Scalars['numeric']['output']>;
  rating_count?: Maybe<Scalars['Int']['output']>;
  servings?: Maybe<Scalars['Int']['output']>;
  total_minutes?: Maybe<Scalars['Int']['output']>;
};

/** order by sum() on columns of table "recipes" */
export type Recipes_Sum_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

/** update columns of table "recipes" */
export type Recipes_Update_Column =
  /** column name */
  | 'calories'
  /** column name */
  | 'category_id'
  /** column name */
  | 'cook_minutes'
  /** column name */
  | 'description'
  /** column name */
  | 'difficulty'
  /** column name */
  | 'prep_minutes'
  /** column name */
  | 'price'
  /** column name */
  | 'servings'
  /** column name */
  | 'title';

export type Recipes_Updates = {
  /** increments the numeric columns with given value of the filtered values */
  _inc?: InputMaybe<Recipes_Inc_Input>;
  /** sets the columns of the filtered rows to the given values */
  _set?: InputMaybe<Recipes_Set_Input>;
  /** filter the rows which have to be updated */
  where: Recipes_Bool_Exp;
};

/** aggregate var_pop on columns */
export type Recipes_Var_Pop_Fields = {
  calories?: Maybe<Scalars['Float']['output']>;
  category_id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Float']['output']>;
  id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Float']['output']>;
  price?: Maybe<Scalars['Float']['output']>;
  rating_average?: Maybe<Scalars['Float']['output']>;
  rating_count?: Maybe<Scalars['Float']['output']>;
  servings?: Maybe<Scalars['Float']['output']>;
  total_minutes?: Maybe<Scalars['Float']['output']>;
};

/** order by var_pop() on columns of table "recipes" */
export type Recipes_Var_Pop_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

/** aggregate var_samp on columns */
export type Recipes_Var_Samp_Fields = {
  calories?: Maybe<Scalars['Float']['output']>;
  category_id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Float']['output']>;
  id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Float']['output']>;
  price?: Maybe<Scalars['Float']['output']>;
  rating_average?: Maybe<Scalars['Float']['output']>;
  rating_count?: Maybe<Scalars['Float']['output']>;
  servings?: Maybe<Scalars['Float']['output']>;
  total_minutes?: Maybe<Scalars['Float']['output']>;
};

/** order by var_samp() on columns of table "recipes" */
export type Recipes_Var_Samp_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

/** aggregate variance on columns */
export type Recipes_Variance_Fields = {
  calories?: Maybe<Scalars['Float']['output']>;
  category_id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_comment_count" */
  comment_count?: Maybe<Scalars['Int']['output']>;
  cook_minutes?: Maybe<Scalars['Float']['output']>;
  id?: Maybe<Scalars['Float']['output']>;
  /** A computed field, executes function "recipe_like_count" */
  like_count?: Maybe<Scalars['Int']['output']>;
  /** A computed field, executes function "recipe_my_rating" */
  my_rating?: Maybe<Scalars['smallint']['output']>;
  prep_minutes?: Maybe<Scalars['Float']['output']>;
  price?: Maybe<Scalars['Float']['output']>;
  rating_average?: Maybe<Scalars['Float']['output']>;
  rating_count?: Maybe<Scalars['Float']['output']>;
  servings?: Maybe<Scalars['Float']['output']>;
  total_minutes?: Maybe<Scalars['Float']['output']>;
};

/** order by variance() on columns of table "recipes" */
export type Recipes_Variance_Order_By = {
  calories?: InputMaybe<Order_By>;
  category_id?: InputMaybe<Order_By>;
  cook_minutes?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  prep_minutes?: InputMaybe<Order_By>;
  price?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  servings?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

export type Related_Recipes_Args = {
  for_recipe?: InputMaybe<Scalars['Int']['input']>;
};

export type Search_Recipes_Args = {
  search?: InputMaybe<Scalars['String']['input']>;
};

/** Boolean expression to compare columns of type "smallint". All fields are combined with logical 'AND'. */
export type Smallint_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['smallint']['input']>;
  _gt?: InputMaybe<Scalars['smallint']['input']>;
  _gte?: InputMaybe<Scalars['smallint']['input']>;
  _in?: InputMaybe<Array<Scalars['smallint']['input']>>;
  _is_null?: InputMaybe<Scalars['Boolean']['input']>;
  _lt?: InputMaybe<Scalars['smallint']['input']>;
  _lte?: InputMaybe<Scalars['smallint']['input']>;
  _neq?: InputMaybe<Scalars['smallint']['input']>;
  _nin?: InputMaybe<Array<Scalars['smallint']['input']>>;
};

export type Subscription_Root = {
  /** An array relationship */
  bookmarks: Array<Bookmarks>;
  /** An aggregate relationship */
  bookmarks_aggregate: Bookmarks_Aggregate;
  /** fetch data from the table: "bookmarks" using primary key columns */
  bookmarks_by_pk?: Maybe<Bookmarks>;
  /** fetch data from the table in a streaming manner: "bookmarks" */
  bookmarks_stream: Array<Bookmarks>;
  /** fetch data from the table: "categories" */
  categories: Array<Categories>;
  /** fetch aggregated fields from the table: "categories" */
  categories_aggregate: Categories_Aggregate;
  /** fetch data from the table: "categories" using primary key columns */
  categories_by_pk?: Maybe<Categories>;
  /** fetch data from the table in a streaming manner: "categories" */
  categories_stream: Array<Categories>;
  /** An array relationship */
  comments: Array<Comments>;
  /** An aggregate relationship */
  comments_aggregate: Comments_Aggregate;
  /** fetch data from the table: "comments" using primary key columns */
  comments_by_pk?: Maybe<Comments>;
  /** fetch data from the table in a streaming manner: "comments" */
  comments_stream: Array<Comments>;
  /** An array relationship */
  likes: Array<Likes>;
  /** An aggregate relationship */
  likes_aggregate: Likes_Aggregate;
  /** fetch data from the table: "likes" using primary key columns */
  likes_by_pk?: Maybe<Likes>;
  /** fetch data from the table in a streaming manner: "likes" */
  likes_stream: Array<Likes>;
  /** An array relationship */
  purchases: Array<Purchases>;
  /** fetch data from the table: "purchases" using primary key columns */
  purchases_by_pk?: Maybe<Purchases>;
  /** fetch data from the table in a streaming manner: "purchases" */
  purchases_stream: Array<Purchases>;
  /** An array relationship */
  ratings: Array<Ratings>;
  /** An aggregate relationship */
  ratings_aggregate: Ratings_Aggregate;
  /** fetch data from the table: "ratings" using primary key columns */
  ratings_by_pk?: Maybe<Ratings>;
  /** fetch data from the table in a streaming manner: "ratings" */
  ratings_stream: Array<Ratings>;
  /** An array relationship */
  recipe_images: Array<Recipe_Images>;
  /** fetch data from the table: "recipe_images" using primary key columns */
  recipe_images_by_pk?: Maybe<Recipe_Images>;
  /** fetch data from the table in a streaming manner: "recipe_images" */
  recipe_images_stream: Array<Recipe_Images>;
  /** An array relationship */
  recipe_ingredients: Array<Recipe_Ingredients>;
  /** fetch data from the table: "recipe_ingredients" using primary key columns */
  recipe_ingredients_by_pk?: Maybe<Recipe_Ingredients>;
  /** fetch data from the table in a streaming manner: "recipe_ingredients" */
  recipe_ingredients_stream: Array<Recipe_Ingredients>;
  /** An array relationship */
  recipe_steps: Array<Recipe_Steps>;
  /** fetch data from the table: "recipe_steps" using primary key columns */
  recipe_steps_by_pk?: Maybe<Recipe_Steps>;
  /** fetch data from the table in a streaming manner: "recipe_steps" */
  recipe_steps_stream: Array<Recipe_Steps>;
  /** An array relationship */
  recipe_tags: Array<Recipe_Tags>;
  /** fetch data from the table: "recipe_tags" using primary key columns */
  recipe_tags_by_pk?: Maybe<Recipe_Tags>;
  /** fetch data from the table in a streaming manner: "recipe_tags" */
  recipe_tags_stream: Array<Recipe_Tags>;
  /** An array relationship */
  recipes: Array<Recipes>;
  /** An aggregate relationship */
  recipes_aggregate: Recipes_Aggregate;
  /** fetch data from the table: "recipes" using primary key columns */
  recipes_by_pk?: Maybe<Recipes>;
  /** fetch data from the table in a streaming manner: "recipes" */
  recipes_stream: Array<Recipes>;
  /** execute function "related_recipes" which returns "recipes" */
  related_recipes: Array<Recipes>;
  /** execute function "related_recipes" and query aggregates on result of table type "recipes" */
  related_recipes_aggregate: Recipes_Aggregate;
  /** execute function "search_recipes" which returns "recipes" */
  search_recipes: Array<Recipes>;
  /** execute function "search_recipes" and query aggregates on result of table type "recipes" */
  search_recipes_aggregate: Recipes_Aggregate;
  /** fetch data from the table: "users" */
  users: Array<Users>;
  /** fetch aggregated fields from the table: "users" */
  users_aggregate: Users_Aggregate;
  /** fetch data from the table: "users" using primary key columns */
  users_by_pk?: Maybe<Users>;
  /** fetch data from the table in a streaming manner: "users" */
  users_stream: Array<Users>;
};


export type Subscription_RootBookmarksArgs = {
  distinct_on?: InputMaybe<Array<Bookmarks_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Bookmarks_Order_By>>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};


export type Subscription_RootBookmarks_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Bookmarks_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Bookmarks_Order_By>>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};


export type Subscription_RootBookmarks_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


export type Subscription_RootBookmarks_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Bookmarks_Stream_Cursor_Input>>;
  where?: InputMaybe<Bookmarks_Bool_Exp>;
};


export type Subscription_RootCategoriesArgs = {
  distinct_on?: InputMaybe<Array<Categories_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Categories_Order_By>>;
  where?: InputMaybe<Categories_Bool_Exp>;
};


export type Subscription_RootCategories_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Categories_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Categories_Order_By>>;
  where?: InputMaybe<Categories_Bool_Exp>;
};


export type Subscription_RootCategories_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Subscription_RootCategories_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Categories_Stream_Cursor_Input>>;
  where?: InputMaybe<Categories_Bool_Exp>;
};


export type Subscription_RootCommentsArgs = {
  distinct_on?: InputMaybe<Array<Comments_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Comments_Order_By>>;
  where?: InputMaybe<Comments_Bool_Exp>;
};


export type Subscription_RootComments_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Comments_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Comments_Order_By>>;
  where?: InputMaybe<Comments_Bool_Exp>;
};


export type Subscription_RootComments_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Subscription_RootComments_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Comments_Stream_Cursor_Input>>;
  where?: InputMaybe<Comments_Bool_Exp>;
};


export type Subscription_RootLikesArgs = {
  distinct_on?: InputMaybe<Array<Likes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Likes_Order_By>>;
  where?: InputMaybe<Likes_Bool_Exp>;
};


export type Subscription_RootLikes_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Likes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Likes_Order_By>>;
  where?: InputMaybe<Likes_Bool_Exp>;
};


export type Subscription_RootLikes_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


export type Subscription_RootLikes_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Likes_Stream_Cursor_Input>>;
  where?: InputMaybe<Likes_Bool_Exp>;
};


export type Subscription_RootPurchasesArgs = {
  distinct_on?: InputMaybe<Array<Purchases_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Purchases_Order_By>>;
  where?: InputMaybe<Purchases_Bool_Exp>;
};


export type Subscription_RootPurchases_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Subscription_RootPurchases_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Purchases_Stream_Cursor_Input>>;
  where?: InputMaybe<Purchases_Bool_Exp>;
};


export type Subscription_RootRatingsArgs = {
  distinct_on?: InputMaybe<Array<Ratings_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Ratings_Order_By>>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};


export type Subscription_RootRatings_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Ratings_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Ratings_Order_By>>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};


export type Subscription_RootRatings_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  user_id: Scalars['uuid']['input'];
};


export type Subscription_RootRatings_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Ratings_Stream_Cursor_Input>>;
  where?: InputMaybe<Ratings_Bool_Exp>;
};


export type Subscription_RootRecipe_ImagesArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Images_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Images_Order_By>>;
  where?: InputMaybe<Recipe_Images_Bool_Exp>;
};


export type Subscription_RootRecipe_Images_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Subscription_RootRecipe_Images_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Recipe_Images_Stream_Cursor_Input>>;
  where?: InputMaybe<Recipe_Images_Bool_Exp>;
};


export type Subscription_RootRecipe_IngredientsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Ingredients_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Ingredients_Order_By>>;
  where?: InputMaybe<Recipe_Ingredients_Bool_Exp>;
};


export type Subscription_RootRecipe_Ingredients_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Subscription_RootRecipe_Ingredients_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Recipe_Ingredients_Stream_Cursor_Input>>;
  where?: InputMaybe<Recipe_Ingredients_Bool_Exp>;
};


export type Subscription_RootRecipe_StepsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Steps_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Steps_Order_By>>;
  where?: InputMaybe<Recipe_Steps_Bool_Exp>;
};


export type Subscription_RootRecipe_Steps_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Subscription_RootRecipe_Steps_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Recipe_Steps_Stream_Cursor_Input>>;
  where?: InputMaybe<Recipe_Steps_Bool_Exp>;
};


export type Subscription_RootRecipe_TagsArgs = {
  distinct_on?: InputMaybe<Array<Recipe_Tags_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipe_Tags_Order_By>>;
  where?: InputMaybe<Recipe_Tags_Bool_Exp>;
};


export type Subscription_RootRecipe_Tags_By_PkArgs = {
  recipe_id: Scalars['Int']['input'];
  tag: Scalars['String']['input'];
};


export type Subscription_RootRecipe_Tags_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Recipe_Tags_Stream_Cursor_Input>>;
  where?: InputMaybe<Recipe_Tags_Bool_Exp>;
};


export type Subscription_RootRecipesArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Subscription_RootRecipes_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Subscription_RootRecipes_By_PkArgs = {
  id: Scalars['Int']['input'];
};


export type Subscription_RootRecipes_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Recipes_Stream_Cursor_Input>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Subscription_RootRelated_RecipesArgs = {
  args: Related_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Subscription_RootRelated_Recipes_AggregateArgs = {
  args: Related_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Subscription_RootSearch_RecipesArgs = {
  args: Search_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Subscription_RootSearch_Recipes_AggregateArgs = {
  args: Search_Recipes_Args;
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Subscription_RootUsersArgs = {
  distinct_on?: InputMaybe<Array<Users_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Users_Order_By>>;
  where?: InputMaybe<Users_Bool_Exp>;
};


export type Subscription_RootUsers_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Users_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Users_Order_By>>;
  where?: InputMaybe<Users_Bool_Exp>;
};


export type Subscription_RootUsers_By_PkArgs = {
  id: Scalars['uuid']['input'];
};


export type Subscription_RootUsers_StreamArgs = {
  batch_size: Scalars['Int']['input'];
  cursor: Array<InputMaybe<Users_Stream_Cursor_Input>>;
  where?: InputMaybe<Users_Bool_Exp>;
};

/** Boolean expression to compare columns of type "timestamptz". All fields are combined with logical 'AND'. */
export type Timestamptz_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['timestamptz']['input']>;
  _gt?: InputMaybe<Scalars['timestamptz']['input']>;
  _gte?: InputMaybe<Scalars['timestamptz']['input']>;
  _in?: InputMaybe<Array<Scalars['timestamptz']['input']>>;
  _is_null?: InputMaybe<Scalars['Boolean']['input']>;
  _lt?: InputMaybe<Scalars['timestamptz']['input']>;
  _lte?: InputMaybe<Scalars['timestamptz']['input']>;
  _neq?: InputMaybe<Scalars['timestamptz']['input']>;
  _nin?: InputMaybe<Array<Scalars['timestamptz']['input']>>;
};

/** columns and relationships of "users" */
export type Users = {
  created_at: Scalars['timestamptz']['output'];
  id: Scalars['uuid']['output'];
  name: Scalars['String']['output'];
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
  /** An array relationship */
  recipes: Array<Recipes>;
  /** An aggregate relationship */
  recipes_aggregate: Recipes_Aggregate;
};


/** columns and relationships of "users" */
export type UsersRecipesArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


/** columns and relationships of "users" */
export type UsersRecipes_AggregateArgs = {
  distinct_on?: InputMaybe<Array<Recipes_Select_Column>>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};

/** aggregated selection of "users" */
export type Users_Aggregate = {
  aggregate?: Maybe<Users_Aggregate_Fields>;
  nodes: Array<Users>;
};

/** aggregate fields of "users" */
export type Users_Aggregate_Fields = {
  avg?: Maybe<Users_Avg_Fields>;
  count: Scalars['Int']['output'];
  max?: Maybe<Users_Max_Fields>;
  min?: Maybe<Users_Min_Fields>;
  stddev?: Maybe<Users_Stddev_Fields>;
  stddev_pop?: Maybe<Users_Stddev_Pop_Fields>;
  stddev_samp?: Maybe<Users_Stddev_Samp_Fields>;
  sum?: Maybe<Users_Sum_Fields>;
  var_pop?: Maybe<Users_Var_Pop_Fields>;
  var_samp?: Maybe<Users_Var_Samp_Fields>;
  variance?: Maybe<Users_Variance_Fields>;
};


/** aggregate fields of "users" */
export type Users_Aggregate_FieldsCountArgs = {
  columns?: InputMaybe<Array<Users_Select_Column>>;
  distinct?: InputMaybe<Scalars['Boolean']['input']>;
};

/** aggregate avg on columns */
export type Users_Avg_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** Boolean expression to filter rows from the table "users". All fields are combined with a logical 'AND'. */
export type Users_Bool_Exp = {
  _and?: InputMaybe<Array<Users_Bool_Exp>>;
  _not?: InputMaybe<Users_Bool_Exp>;
  _or?: InputMaybe<Array<Users_Bool_Exp>>;
  created_at?: InputMaybe<Timestamptz_Comparison_Exp>;
  id?: InputMaybe<Uuid_Comparison_Exp>;
  name?: InputMaybe<String_Comparison_Exp>;
  recipe_count?: InputMaybe<Int_Comparison_Exp>;
  recipes?: InputMaybe<Recipes_Bool_Exp>;
  recipes_aggregate?: InputMaybe<Recipes_Aggregate_Bool_Exp>;
};

/** aggregate max on columns */
export type Users_Max_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  id?: Maybe<Scalars['uuid']['output']>;
  name?: Maybe<Scalars['String']['output']>;
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** aggregate min on columns */
export type Users_Min_Fields = {
  created_at?: Maybe<Scalars['timestamptz']['output']>;
  id?: Maybe<Scalars['uuid']['output']>;
  name?: Maybe<Scalars['String']['output']>;
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** Ordering options when selecting data from "users". */
export type Users_Order_By = {
  created_at?: InputMaybe<Order_By>;
  id?: InputMaybe<Order_By>;
  name?: InputMaybe<Order_By>;
  recipe_count?: InputMaybe<Order_By>;
  recipes_aggregate?: InputMaybe<Recipes_Aggregate_Order_By>;
};

/** select columns of table "users" */
export type Users_Select_Column =
  /** column name */
  | 'created_at'
  /** column name */
  | 'id'
  /** column name */
  | 'name';

/** aggregate stddev on columns */
export type Users_Stddev_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** aggregate stddev_pop on columns */
export type Users_Stddev_Pop_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** aggregate stddev_samp on columns */
export type Users_Stddev_Samp_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** Streaming cursor of the table "users" */
export type Users_Stream_Cursor_Input = {
  /** Stream column input with initial value */
  initial_value: Users_Stream_Cursor_Value_Input;
  /** cursor ordering */
  ordering?: InputMaybe<Cursor_Ordering>;
};

/** Initial value of the column from where the streaming should start */
export type Users_Stream_Cursor_Value_Input = {
  created_at?: InputMaybe<Scalars['timestamptz']['input']>;
  id?: InputMaybe<Scalars['uuid']['input']>;
  name?: InputMaybe<Scalars['String']['input']>;
};

/** aggregate sum on columns */
export type Users_Sum_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** aggregate var_pop on columns */
export type Users_Var_Pop_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** aggregate var_samp on columns */
export type Users_Var_Samp_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** aggregate variance on columns */
export type Users_Variance_Fields = {
  /** A computed field, executes function "user_recipe_count" */
  recipe_count?: Maybe<Scalars['Int']['output']>;
};

/** Boolean expression to compare columns of type "uuid". All fields are combined with logical 'AND'. */
export type Uuid_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['uuid']['input']>;
  _gt?: InputMaybe<Scalars['uuid']['input']>;
  _gte?: InputMaybe<Scalars['uuid']['input']>;
  _in?: InputMaybe<Array<Scalars['uuid']['input']>>;
  _is_null?: InputMaybe<Scalars['Boolean']['input']>;
  _lt?: InputMaybe<Scalars['uuid']['input']>;
  _lte?: InputMaybe<Scalars['uuid']['input']>;
  _neq?: InputMaybe<Scalars['uuid']['input']>;
  _nin?: InputMaybe<Array<Scalars['uuid']['input']>>;
};

export type LoginMutationVariables = Exact<{
  email: Scalars['String']['input'];
  password: Scalars['String']['input'];
}>;


export type LoginMutation = { login?: { access_token: string } | null };

export type RegisterMutationVariables = Exact<{
  name: Scalars['String']['input'];
  email: Scalars['String']['input'];
  password: Scalars['String']['input'];
}>;


export type RegisterMutation = { register?: { message: string } | null };

export type RefreshTokenMutationVariables = Exact<{ [key: string]: never; }>;


export type RefreshTokenMutation = { refresh_token?: { access_token: string } | null };

export type LogoutMutationVariables = Exact<{ [key: string]: never; }>;


export type LogoutMutation = { logout?: { message: string } | null };

export type ForgotPasswordMutationVariables = Exact<{
  email: Scalars['String']['input'];
}>;


export type ForgotPasswordMutation = { forgot_password?: { message: string } | null };

export type ResetPasswordMutationVariables = Exact<{
  token: Scalars['String']['input'];
  password: Scalars['String']['input'];
}>;


export type ResetPasswordMutation = { reset_password?: { message: string } | null };

export type InitiatePaymentMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type InitiatePaymentMutation = { initiate_payment?: { checkout_url: string, tx_ref: string } | null };

export type VerifyPaymentMutationVariables = Exact<{
  txRef: Scalars['String']['input'];
}>;


export type VerifyPaymentMutation = { verify_payment?: { status: string } | null };

export type CreateRecipeMutationVariables = Exact<{
  object: Recipes_Insert_Input;
}>;


export type CreateRecipeMutation = { insert_recipes_one?: { id: number, title: string } | null };

export type UpdateRecipeMutationVariables = Exact<{
  id: Scalars['Int']['input'];
  set: Recipes_Set_Input;
  ingredients: Array<Recipe_Ingredients_Insert_Input> | Recipe_Ingredients_Insert_Input;
  steps: Array<Recipe_Steps_Insert_Input> | Recipe_Steps_Insert_Input;
  tags: Array<Recipe_Tags_Insert_Input> | Recipe_Tags_Insert_Input;
}>;


export type UpdateRecipeMutation = { update_recipes_by_pk?: { id: number } | null, delete_recipe_ingredients?: { affected_rows: number } | null, delete_recipe_steps?: { affected_rows: number } | null, delete_recipe_tags?: { affected_rows: number } | null, insert_recipe_ingredients?: { affected_rows: number } | null, insert_recipe_steps?: { affected_rows: number } | null, insert_recipe_tags?: { affected_rows: number } | null };

export type RemoveRecipeMutationVariables = Exact<{
  id: Scalars['Int']['input'];
}>;


export type RemoveRecipeMutation = { delete_recipe?: { message: string } | null };

export type DeleteRecipeMutationVariables = Exact<{
  id: Scalars['Int']['input'];
}>;


export type DeleteRecipeMutation = { delete_recipes_by_pk?: { id: number } | null };

export type UploadRecipeImageMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
  filename: Scalars['String']['input'];
  content: Scalars['String']['input'];
}>;


export type UploadRecipeImageMutation = { upload_recipe_image?: { id: number, image_url: string, is_featured: boolean } | null };

export type DeleteRecipeImageMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
  imageId: Scalars['Int']['input'];
}>;


export type DeleteRecipeImageMutation = { delete_recipe_image?: { message: string } | null };

export type SetFeaturedImageMutationVariables = Exact<{
  imageId: Scalars['Int']['input'];
}>;


export type SetFeaturedImageMutation = { update_recipe_images_by_pk?: { id: number } | null };

export type MyPurchasesQueryVariables = Exact<{ [key: string]: never; }>;


export type MyPurchasesQuery = { purchases: Array<{ id: number, recipe: { id: number, user_id: string, title: string, description: string, prep_minutes: number, cook_minutes: number, total_minutes?: number | null, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, author: { id: string, name: string }, category?: { id: number, name: string, slug: string } | null, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> } }> };

export type HasPurchasedQueryVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type HasPurchasedQuery = { purchases: Array<{ id: number }> };

export type RecipeSummaryFieldsFragment = { id: number, user_id: string, title: string, description: string, prep_minutes: number, cook_minutes: number, total_minutes?: number | null, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, author: { id: string, name: string }, category?: { id: number, name: string, slug: string } | null, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> };

export type RecipeListQueryVariables = Exact<{
  where?: InputMaybe<Recipes_Bool_Exp>;
  limit?: InputMaybe<Scalars['Int']['input']>;
}>;


export type RecipeListQuery = { recipes: Array<{ id: number, user_id: string, title: string, description: string, prep_minutes: number, cook_minutes: number, total_minutes?: number | null, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, author: { id: string, name: string }, category?: { id: number, name: string, slug: string } | null, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> }> };

export type RecipeByIdQueryVariables = Exact<{
  id: Scalars['Int']['input'];
}>;


export type RecipeByIdQuery = { recipes_by_pk?: { id: number, user_id: string, title: string, description: string, prep_minutes: number, cook_minutes: number, total_minutes?: number | null, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, recipe_ingredients: Array<{ id: number, position: number, name: string, quantity?: number | string | null, unit?: string | null, note?: string | null }>, recipe_steps: Array<{ id: number, position: number, instruction: string, duration_minutes?: number | null }>, author: { id: string, name: string }, category?: { id: number, name: string, slug: string } | null, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> } | null };

export type MyRecipesQueryVariables = Exact<{
  userId: Scalars['uuid']['input'];
}>;


export type MyRecipesQuery = { recipes: Array<{ id: number, user_id: string, title: string, description: string, prep_minutes: number, cook_minutes: number, total_minutes?: number | null, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, author: { id: string, name: string }, category?: { id: number, name: string, slug: string } | null, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> }> };

export type CategoryFieldsFragment = { id: number, name: string, slug: string, description: string, recipes_aggregate: { aggregate?: { count: number } | null } };

export type CategoriesQueryVariables = Exact<{ [key: string]: never; }>;


export type CategoriesQuery = { categories: Array<{ id: number, name: string, slug: string, description: string, recipes_aggregate: { aggregate?: { count: number } | null } }> };

export type CategoryBySlugQueryVariables = Exact<{
  slug: Scalars['String']['input'];
}>;


export type CategoryBySlugQuery = { categories: Array<{ id: number, name: string, slug: string, description: string, recipes_aggregate: { aggregate?: { count: number } | null } }> };

export type CreatorByIdQueryVariables = Exact<{
  id: Scalars['uuid']['input'];
}>;


export type CreatorByIdQuery = { users_by_pk?: { id: string, name: string, recipe_count?: number | null } | null };

export type RecipeSocialStateQueryVariables = Exact<{
  id: Scalars['Int']['input'];
}>;


export type RecipeSocialStateQuery = { recipes_by_pk?: { id: number, like_count?: number | null, comment_count?: number | null, is_liked_by_me?: boolean | null, is_bookmarked_by_me?: boolean | null, my_rating?: any | null } | null };

export type LikeRecipeMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type LikeRecipeMutation = { insert_likes_one?: { recipe_id: number } | null };

export type UnlikeRecipeMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type UnlikeRecipeMutation = { delete_likes?: { affected_rows: number } | null };

export type BookmarkRecipeMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type BookmarkRecipeMutation = { insert_bookmarks_one?: { recipe_id: number } | null };

export type UnbookmarkRecipeMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type UnbookmarkRecipeMutation = { delete_bookmarks?: { affected_rows: number } | null };

export type RateRecipeMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
  rating: Scalars['smallint']['input'];
}>;


export type RateRecipeMutation = { insert_ratings_one?: { recipe_id: number, rating: any } | null };

export type CommentFieldsFragment = { id: number, body: string, created_at: string, user_id: string, author: { id: string, name: string } };

export type RecipeCommentsQueryVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type RecipeCommentsQuery = { comments: Array<{ id: number, body: string, created_at: string, user_id: string, author: { id: string, name: string } }> };

export type AddCommentMutationVariables = Exact<{
  recipeId: Scalars['Int']['input'];
  body: Scalars['String']['input'];
}>;


export type AddCommentMutation = { insert_comments_one?: { id: number, body: string, created_at: string, user_id: string, author: { id: string, name: string } } | null };

export type DeleteCommentMutationVariables = Exact<{
  id: Scalars['Int']['input'];
}>;


export type DeleteCommentMutation = { delete_comments_by_pk?: { id: number } | null };

export type MyBookmarkIdsQueryVariables = Exact<{ [key: string]: never; }>;


export type MyBookmarkIdsQuery = { bookmarks: Array<{ recipe_id: number }> };

export type MyBookmarksQueryVariables = Exact<{ [key: string]: never; }>;


export type MyBookmarksQuery = { bookmarks: Array<{ recipe: { id: number, user_id: string, title: string, description: string, prep_minutes: number, cook_minutes: number, total_minutes?: number | null, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, author: { id: string, name: string }, category?: { id: number, name: string, slug: string } | null, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> } }> };

export const RecipeSummaryFieldsFragmentDoc = {"kind":"Document","definitions":[{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}},{"kind":"Field","name":{"kind":"Name","value":"category"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}}]}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<RecipeSummaryFieldsFragment, unknown>;
export const CategoryFieldsFragmentDoc = {"kind":"Document","definitions":[{"kind":"FragmentDefinition","name":{"kind":"Name","value":"CategoryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"categories"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"recipes_aggregate"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"aggregate"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"count"}}]}}]}}]}}]} as unknown as DocumentNode<CategoryFieldsFragment, unknown>;
export const CommentFieldsFragmentDoc = {"kind":"Document","definitions":[{"kind":"FragmentDefinition","name":{"kind":"Name","value":"CommentFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"comments"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"body"}},{"kind":"Field","name":{"kind":"Name","value":"created_at"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}}]}}]} as unknown as DocumentNode<CommentFieldsFragment, unknown>;
export const LoginDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"Login"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"email"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"password"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"login"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"email"},"value":{"kind":"Variable","name":{"kind":"Name","value":"email"}}},{"kind":"Argument","name":{"kind":"Name","value":"password"},"value":{"kind":"Variable","name":{"kind":"Name","value":"password"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"access_token"}}]}}]}}]} as unknown as DocumentNode<LoginMutation, LoginMutationVariables>;
export const RegisterDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"Register"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"name"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"email"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"password"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"register"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"name"},"value":{"kind":"Variable","name":{"kind":"Name","value":"name"}}},{"kind":"Argument","name":{"kind":"Name","value":"email"},"value":{"kind":"Variable","name":{"kind":"Name","value":"email"}}},{"kind":"Argument","name":{"kind":"Name","value":"password"},"value":{"kind":"Variable","name":{"kind":"Name","value":"password"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"message"}}]}}]}}]} as unknown as DocumentNode<RegisterMutation, RegisterMutationVariables>;
export const RefreshTokenDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"RefreshToken"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"refresh_token"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"access_token"}}]}}]}}]} as unknown as DocumentNode<RefreshTokenMutation, RefreshTokenMutationVariables>;
export const LogoutDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"Logout"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"logout"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"message"}}]}}]}}]} as unknown as DocumentNode<LogoutMutation, LogoutMutationVariables>;
export const ForgotPasswordDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"ForgotPassword"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"email"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"forgot_password"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"email"},"value":{"kind":"Variable","name":{"kind":"Name","value":"email"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"message"}}]}}]}}]} as unknown as DocumentNode<ForgotPasswordMutation, ForgotPasswordMutationVariables>;
export const ResetPasswordDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"ResetPassword"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"token"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"password"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"reset_password"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"token"},"value":{"kind":"Variable","name":{"kind":"Name","value":"token"}}},{"kind":"Argument","name":{"kind":"Name","value":"password"},"value":{"kind":"Variable","name":{"kind":"Name","value":"password"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"message"}}]}}]}}]} as unknown as DocumentNode<ResetPasswordMutation, ResetPasswordMutationVariables>;
export const InitiatePaymentDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"InitiatePayment"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"initiate_payment"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"checkout_url"}},{"kind":"Field","name":{"kind":"Name","value":"tx_ref"}}]}}]}}]} as unknown as DocumentNode<InitiatePaymentMutation, InitiatePaymentMutationVariables>;
export const VerifyPaymentDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"VerifyPayment"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"txRef"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"verify_payment"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"tx_ref"},"value":{"kind":"Variable","name":{"kind":"Name","value":"txRef"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"status"}}]}}]}}]} as unknown as DocumentNode<VerifyPaymentMutation, VerifyPaymentMutationVariables>;
export const CreateRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"CreateRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"object"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"recipes_insert_input"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"insert_recipes_one"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"object"},"value":{"kind":"Variable","name":{"kind":"Name","value":"object"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"title"}}]}}]}}]} as unknown as DocumentNode<CreateRecipeMutation, CreateRecipeMutationVariables>;
export const UpdateRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"UpdateRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"set"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"recipes_set_input"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"ingredients"}},"type":{"kind":"NonNullType","type":{"kind":"ListType","type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"recipe_ingredients_insert_input"}}}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"steps"}},"type":{"kind":"NonNullType","type":{"kind":"ListType","type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"recipe_steps_insert_input"}}}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"tags"}},"type":{"kind":"NonNullType","type":{"kind":"ListType","type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"recipe_tags_insert_input"}}}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"update_recipes_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"pk_columns"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}]}},{"kind":"Argument","name":{"kind":"Name","value":"_set"},"value":{"kind":"Variable","name":{"kind":"Name","value":"set"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}}]}},{"kind":"Field","name":{"kind":"Name","value":"delete_recipe_ingredients"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}},{"kind":"Field","name":{"kind":"Name","value":"delete_recipe_steps"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}},{"kind":"Field","name":{"kind":"Name","value":"delete_recipe_tags"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}},{"kind":"Field","name":{"kind":"Name","value":"insert_recipe_ingredients"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"objects"},"value":{"kind":"Variable","name":{"kind":"Name","value":"ingredients"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}},{"kind":"Field","name":{"kind":"Name","value":"insert_recipe_steps"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"objects"},"value":{"kind":"Variable","name":{"kind":"Name","value":"steps"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}},{"kind":"Field","name":{"kind":"Name","value":"insert_recipe_tags"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"objects"},"value":{"kind":"Variable","name":{"kind":"Name","value":"tags"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}}]}}]} as unknown as DocumentNode<UpdateRecipeMutation, UpdateRecipeMutationVariables>;
export const RemoveRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"RemoveRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"delete_recipe"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"message"}}]}}]}}]} as unknown as DocumentNode<RemoveRecipeMutation, RemoveRecipeMutationVariables>;
export const DeleteRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"DeleteRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"delete_recipes_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}}]}}]}}]} as unknown as DocumentNode<DeleteRecipeMutation, DeleteRecipeMutationVariables>;
export const UploadRecipeImageDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"UploadRecipeImage"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"filename"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"content"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"upload_recipe_image"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}},{"kind":"Argument","name":{"kind":"Name","value":"filename"},"value":{"kind":"Variable","name":{"kind":"Name","value":"filename"}}},{"kind":"Argument","name":{"kind":"Name","value":"content_base64"},"value":{"kind":"Variable","name":{"kind":"Name","value":"content"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}}]}}]} as unknown as DocumentNode<UploadRecipeImageMutation, UploadRecipeImageMutationVariables>;
export const DeleteRecipeImageDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"DeleteRecipeImage"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"imageId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"delete_recipe_image"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}},{"kind":"Argument","name":{"kind":"Name","value":"image_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"imageId"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"message"}}]}}]}}]} as unknown as DocumentNode<DeleteRecipeImageMutation, DeleteRecipeImageMutationVariables>;
export const SetFeaturedImageDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"SetFeaturedImage"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"imageId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"update_recipe_images_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"pk_columns"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"imageId"}}}]}},{"kind":"Argument","name":{"kind":"Name","value":"_set"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"is_featured"},"value":{"kind":"BooleanValue","value":true}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}}]}}]}}]} as unknown as DocumentNode<SetFeaturedImageMutation, SetFeaturedImageMutationVariables>;
export const MyPurchasesDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"MyPurchases"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"purchases"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"status"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"StringValue","value":"success","block":false}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"recipe"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}},{"kind":"Field","name":{"kind":"Name","value":"category"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}}]}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<MyPurchasesQuery, MyPurchasesQueryVariables>;
export const HasPurchasedDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"HasPurchased"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"purchases"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}]}},{"kind":"ObjectField","name":{"kind":"Name","value":"status"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"StringValue","value":"success","block":false}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"limit"},"value":{"kind":"IntValue","value":"1"}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}}]}}]}}]} as unknown as DocumentNode<HasPurchasedQuery, HasPurchasedQueryVariables>;
export const RecipeListDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"RecipeList"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"where"}},"type":{"kind":"NamedType","name":{"kind":"Name","value":"recipes_bool_exp"}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"limit"}},"type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}},"defaultValue":{"kind":"IntValue","value":"24"}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"Variable","name":{"kind":"Name","value":"where"}}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"rating_average"},"value":{"kind":"EnumValue","value":"desc_nulls_last"}}]},{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"rating_count"},"value":{"kind":"EnumValue","value":"desc"}}]}]}},{"kind":"Argument","name":{"kind":"Name","value":"limit"},"value":{"kind":"Variable","name":{"kind":"Name","value":"limit"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}},{"kind":"Field","name":{"kind":"Name","value":"category"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}}]}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<RecipeListQuery, RecipeListQueryVariables>;
export const RecipeByIdDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"RecipeById"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_ingredients"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"position"},"value":{"kind":"EnumValue","value":"asc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"position"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"quantity"}},{"kind":"Field","name":{"kind":"Name","value":"unit"}},{"kind":"Field","name":{"kind":"Name","value":"note"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_steps"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"position"},"value":{"kind":"EnumValue","value":"asc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"position"}},{"kind":"Field","name":{"kind":"Name","value":"instruction"}},{"kind":"Field","name":{"kind":"Name","value":"duration_minutes"}}]}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}},{"kind":"Field","name":{"kind":"Name","value":"category"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}}]}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<RecipeByIdQuery, RecipeByIdQueryVariables>;
export const MyRecipesDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"MyRecipes"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"userId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"uuid"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"user_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"userId"}}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}},{"kind":"Field","name":{"kind":"Name","value":"category"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}}]}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<MyRecipesQuery, MyRecipesQueryVariables>;
export const CategoriesDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"Categories"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"categories"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"name"},"value":{"kind":"EnumValue","value":"asc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"CategoryFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"CategoryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"categories"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"recipes_aggregate"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"aggregate"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"count"}}]}}]}}]}}]} as unknown as DocumentNode<CategoriesQuery, CategoriesQueryVariables>;
export const CategoryBySlugDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"CategoryBySlug"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"slug"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"categories"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"slug"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"slug"}}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"limit"},"value":{"kind":"IntValue","value":"1"}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"CategoryFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"CategoryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"categories"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"recipes_aggregate"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"aggregate"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"count"}}]}}]}}]}}]} as unknown as DocumentNode<CategoryBySlugQuery, CategoryBySlugQueryVariables>;
export const CreatorByIdDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"CreatorById"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"uuid"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"users_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_count"}}]}}]}}]} as unknown as DocumentNode<CreatorByIdQuery, CreatorByIdQueryVariables>;
export const RecipeSocialStateDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"RecipeSocialState"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"like_count"}},{"kind":"Field","name":{"kind":"Name","value":"comment_count"}},{"kind":"Field","name":{"kind":"Name","value":"is_liked_by_me"}},{"kind":"Field","name":{"kind":"Name","value":"is_bookmarked_by_me"}},{"kind":"Field","name":{"kind":"Name","value":"my_rating"}}]}}]}}]} as unknown as DocumentNode<RecipeSocialStateQuery, RecipeSocialStateQueryVariables>;
export const LikeRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"LikeRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"insert_likes_one"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"object"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}]}},{"kind":"Argument","name":{"kind":"Name","value":"on_conflict"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"constraint"},"value":{"kind":"EnumValue","value":"likes_pkey"}},{"kind":"ObjectField","name":{"kind":"Name","value":"update_columns"},"value":{"kind":"ListValue","values":[]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipe_id"}}]}}]}}]} as unknown as DocumentNode<LikeRecipeMutation, LikeRecipeMutationVariables>;
export const UnlikeRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"UnlikeRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"delete_likes"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}}]}}]} as unknown as DocumentNode<UnlikeRecipeMutation, UnlikeRecipeMutationVariables>;
export const BookmarkRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"BookmarkRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"insert_bookmarks_one"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"object"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}]}},{"kind":"Argument","name":{"kind":"Name","value":"on_conflict"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"constraint"},"value":{"kind":"EnumValue","value":"bookmarks_pkey"}},{"kind":"ObjectField","name":{"kind":"Name","value":"update_columns"},"value":{"kind":"ListValue","values":[]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipe_id"}}]}}]}}]} as unknown as DocumentNode<BookmarkRecipeMutation, BookmarkRecipeMutationVariables>;
export const UnbookmarkRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"UnbookmarkRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"delete_bookmarks"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"affected_rows"}}]}}]}}]} as unknown as DocumentNode<UnbookmarkRecipeMutation, UnbookmarkRecipeMutationVariables>;
export const RateRecipeDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"RateRecipe"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"rating"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"smallint"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"insert_ratings_one"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"object"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}},{"kind":"ObjectField","name":{"kind":"Name","value":"rating"},"value":{"kind":"Variable","name":{"kind":"Name","value":"rating"}}}]}},{"kind":"Argument","name":{"kind":"Name","value":"on_conflict"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"constraint"},"value":{"kind":"EnumValue","value":"ratings_pkey"}},{"kind":"ObjectField","name":{"kind":"Name","value":"update_columns"},"value":{"kind":"ListValue","values":[{"kind":"EnumValue","value":"rating"}]}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipe_id"}},{"kind":"Field","name":{"kind":"Name","value":"rating"}}]}}]}}]} as unknown as DocumentNode<RateRecipeMutation, RateRecipeMutationVariables>;
export const RecipeCommentsDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"RecipeComments"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"comments"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}},{"kind":"Argument","name":{"kind":"Name","value":"limit"},"value":{"kind":"IntValue","value":"100"}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"CommentFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"CommentFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"comments"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"body"}},{"kind":"Field","name":{"kind":"Name","value":"created_at"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}}]}}]} as unknown as DocumentNode<RecipeCommentsQuery, RecipeCommentsQueryVariables>;
export const AddCommentDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"AddComment"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"body"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"insert_comments_one"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"object"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}},{"kind":"ObjectField","name":{"kind":"Name","value":"body"},"value":{"kind":"Variable","name":{"kind":"Name","value":"body"}}}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"CommentFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"CommentFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"comments"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"body"}},{"kind":"Field","name":{"kind":"Name","value":"created_at"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}}]}}]} as unknown as DocumentNode<AddCommentMutation, AddCommentMutationVariables>;
export const DeleteCommentDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"mutation","name":{"kind":"Name","value":"DeleteComment"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"delete_comments_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}}]}}]}}]} as unknown as DocumentNode<DeleteCommentMutation, DeleteCommentMutationVariables>;
export const MyBookmarkIdsDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"MyBookmarkIds"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"bookmarks"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipe_id"}}]}}]}}]} as unknown as DocumentNode<MyBookmarkIdsQuery, MyBookmarkIdsQueryVariables>;
export const MyBookmarksDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"MyBookmarks"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"bookmarks"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipe"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"author"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}}]}},{"kind":"Field","name":{"kind":"Name","value":"category"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"slug"}}]}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<MyBookmarksQuery, MyBookmarksQueryVariables>;