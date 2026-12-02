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
  timestamptz: { input: string; output: string; }
};

export type Int_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['Int']['input']>;
  _gte?: InputMaybe<Scalars['Int']['input']>;
  _in?: InputMaybe<Array<Scalars['Int']['input']>>;
  _lte?: InputMaybe<Scalars['Int']['input']>;
};

export type String_Comparison_Exp = {
  _eq?: InputMaybe<Scalars['String']['input']>;
  _ilike?: InputMaybe<Scalars['String']['input']>;
  _in?: InputMaybe<Array<Scalars['String']['input']>>;
};

export type Order_By =
  | 'asc'
  | 'asc_nulls_last'
  | 'desc'
  | 'desc_nulls_last';

/** Row-level permissions must limit a user to their own purchases (docs/hasura.md). */
export type Purchases = {
  created_at: Scalars['timestamptz']['output'];
  id: Scalars['Int']['output'];
  recipe?: Maybe<Recipes>;
  recipe_id: Scalars['Int']['output'];
  status: Scalars['String']['output'];
};

export type Purchases_Bool_Exp = {
  _and?: InputMaybe<Array<Purchases_Bool_Exp>>;
  recipe_id?: InputMaybe<Int_Comparison_Exp>;
  status?: InputMaybe<String_Comparison_Exp>;
};

export type Purchases_Order_By = {
  created_at?: InputMaybe<Order_By>;
};

export type Query_Root = {
  purchases: Array<Purchases>;
  recipes: Array<Recipes>;
  recipes_by_pk?: Maybe<Recipes>;
};


export type Query_RootPurchasesArgs = {
  limit?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Purchases_Order_By>>;
  where?: InputMaybe<Purchases_Bool_Exp>;
};


export type Query_RootRecipesArgs = {
  limit?: InputMaybe<Scalars['Int']['input']>;
  offset?: InputMaybe<Scalars['Int']['input']>;
  order_by?: InputMaybe<Array<Recipes_Order_By>>;
  where?: InputMaybe<Recipes_Bool_Exp>;
};


export type Query_RootRecipes_By_PkArgs = {
  id: Scalars['Int']['input'];
};

export type Recipe_Images = {
  id: Scalars['Int']['output'];
  image_url: Scalars['String']['output'];
  is_featured: Scalars['Boolean']['output'];
};

export type Recipe_Ingredients = {
  id: Scalars['Int']['output'];
  name: Scalars['String']['output'];
  note?: Maybe<Scalars['String']['output']>;
  position: Scalars['Int']['output'];
  /** Null for "to taste" style ingredients. */
  quantity?: Maybe<Scalars['numeric']['output']>;
  unit?: Maybe<Scalars['String']['output']>;
};

export type Recipe_Ingredients_Order_By = {
  position?: InputMaybe<Order_By>;
};

export type Recipe_Steps = {
  duration_minutes?: Maybe<Scalars['Int']['output']>;
  id: Scalars['Int']['output'];
  instruction: Scalars['String']['output'];
  position: Scalars['Int']['output'];
};

export type Recipe_Steps_Order_By = {
  position?: InputMaybe<Order_By>;
};

export type Recipe_Tags = {
  tag: Scalars['String']['output'];
};

export type Recipe_Tags_Bool_Exp = {
  tag?: InputMaybe<String_Comparison_Exp>;
};

export type Recipes = {
  calories?: Maybe<Scalars['Int']['output']>;
  cook_minutes: Scalars['Int']['output'];
  created_at: Scalars['timestamptz']['output'];
  description?: Maybe<Scalars['String']['output']>;
  difficulty: Scalars['String']['output'];
  id: Scalars['Int']['output'];
  prep_minutes: Scalars['Int']['output'];
  /** Null or 0 means free. */
  price?: Maybe<Scalars['numeric']['output']>;
  rating_average?: Maybe<Scalars['numeric']['output']>;
  rating_count: Scalars['Int']['output'];
  recipe_images: Array<Recipe_Images>;
  recipe_ingredients: Array<Recipe_Ingredients>;
  recipe_steps: Array<Recipe_Steps>;
  recipe_tags: Array<Recipe_Tags>;
  servings: Scalars['Int']['output'];
  title: Scalars['String']['output'];
  total_minutes: Scalars['Int']['output'];
  /** Owner (users.id). */
  user_id: Scalars['String']['output'];
};


export type RecipesRecipe_IngredientsArgs = {
  order_by?: InputMaybe<Array<Recipe_Ingredients_Order_By>>;
};


export type RecipesRecipe_StepsArgs = {
  order_by?: InputMaybe<Array<Recipe_Steps_Order_By>>;
};

export type Recipes_Bool_Exp = {
  _and?: InputMaybe<Array<Recipes_Bool_Exp>>;
  _or?: InputMaybe<Array<Recipes_Bool_Exp>>;
  id?: InputMaybe<Int_Comparison_Exp>;
  recipe_tags?: InputMaybe<Recipe_Tags_Bool_Exp>;
  title?: InputMaybe<String_Comparison_Exp>;
  total_minutes?: InputMaybe<Int_Comparison_Exp>;
  user_id?: InputMaybe<String_Comparison_Exp>;
};

export type Recipes_Order_By = {
  created_at?: InputMaybe<Order_By>;
  rating_average?: InputMaybe<Order_By>;
  rating_count?: InputMaybe<Order_By>;
  total_minutes?: InputMaybe<Order_By>;
};

export type MyPurchasesQueryVariables = Exact<{ [key: string]: never; }>;


export type MyPurchasesQuery = { purchases: Array<{ id: number, recipe?: { id: number, user_id: string, title: string, description?: string | null, prep_minutes: number, cook_minutes: number, total_minutes: number, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> } | null }> };

export type HasPurchasedQueryVariables = Exact<{
  recipeId: Scalars['Int']['input'];
}>;


export type HasPurchasedQuery = { purchases: Array<{ id: number }> };

export type RecipeSummaryFieldsFragment = { id: number, user_id: string, title: string, description?: string | null, prep_minutes: number, cook_minutes: number, total_minutes: number, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> };

export type RecipeListQueryVariables = Exact<{
  where?: InputMaybe<Recipes_Bool_Exp>;
  limit?: InputMaybe<Scalars['Int']['input']>;
}>;


export type RecipeListQuery = { recipes: Array<{ id: number, user_id: string, title: string, description?: string | null, prep_minutes: number, cook_minutes: number, total_minutes: number, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> }> };

export type RecipeByIdQueryVariables = Exact<{
  id: Scalars['Int']['input'];
}>;


export type RecipeByIdQuery = { recipes_by_pk?: { id: number, user_id: string, title: string, description?: string | null, prep_minutes: number, cook_minutes: number, total_minutes: number, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, recipe_ingredients: Array<{ id: number, position: number, name: string, quantity?: number | string | null, unit?: string | null, note?: string | null }>, recipe_steps: Array<{ id: number, position: number, instruction: string, duration_minutes?: number | null }>, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> } | null };

export type RecipesByIdsQueryVariables = Exact<{
  ids: Array<Scalars['Int']['input']> | Scalars['Int']['input'];
}>;


export type RecipesByIdsQuery = { recipes: Array<{ id: number, user_id: string, title: string, description?: string | null, prep_minutes: number, cook_minutes: number, total_minutes: number, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> }> };

export type MyRecipesQueryVariables = Exact<{
  userId: Scalars['String']['input'];
}>;


export type MyRecipesQuery = { recipes: Array<{ id: number, user_id: string, title: string, description?: string | null, prep_minutes: number, cook_minutes: number, total_minutes: number, servings: number, calories?: number | null, difficulty: string, price?: number | string | null, rating_average?: number | string | null, rating_count: number, recipe_images: Array<{ id: number, image_url: string, is_featured: boolean }>, recipe_tags: Array<{ tag: string }> }> };

export const RecipeSummaryFieldsFragmentDoc = {"kind":"Document","definitions":[{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<RecipeSummaryFieldsFragment, unknown>;
export const MyPurchasesDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"MyPurchases"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"purchases"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"status"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"StringValue","value":"success","block":false}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"recipe"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<MyPurchasesQuery, MyPurchasesQueryVariables>;
export const HasPurchasedDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"HasPurchased"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"purchases"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"recipe_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"recipeId"}}}]}},{"kind":"ObjectField","name":{"kind":"Name","value":"status"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"StringValue","value":"success","block":false}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"limit"},"value":{"kind":"IntValue","value":"1"}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}}]}}]}}]} as unknown as DocumentNode<HasPurchasedQuery, HasPurchasedQueryVariables>;
export const RecipeListDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"RecipeList"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"where"}},"type":{"kind":"NamedType","name":{"kind":"Name","value":"recipes_bool_exp"}}},{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"limit"}},"type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}},"defaultValue":{"kind":"IntValue","value":"24"}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"Variable","name":{"kind":"Name","value":"where"}}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"rating_average"},"value":{"kind":"EnumValue","value":"desc_nulls_last"}}]},{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"rating_count"},"value":{"kind":"EnumValue","value":"desc"}}]}]}},{"kind":"Argument","name":{"kind":"Name","value":"limit"},"value":{"kind":"Variable","name":{"kind":"Name","value":"limit"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<RecipeListQuery, RecipeListQueryVariables>;
export const RecipeByIdDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"RecipeById"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"id"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes_by_pk"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"id"},"value":{"kind":"Variable","name":{"kind":"Name","value":"id"}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_ingredients"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"position"},"value":{"kind":"EnumValue","value":"asc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"position"}},{"kind":"Field","name":{"kind":"Name","value":"name"}},{"kind":"Field","name":{"kind":"Name","value":"quantity"}},{"kind":"Field","name":{"kind":"Name","value":"unit"}},{"kind":"Field","name":{"kind":"Name","value":"note"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_steps"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"position"},"value":{"kind":"EnumValue","value":"asc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"position"}},{"kind":"Field","name":{"kind":"Name","value":"instruction"}},{"kind":"Field","name":{"kind":"Name","value":"duration_minutes"}}]}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<RecipeByIdQuery, RecipeByIdQueryVariables>;
export const RecipesByIdsDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"RecipesByIds"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"ids"}},"type":{"kind":"NonNullType","type":{"kind":"ListType","type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"Int"}}}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_in"},"value":{"kind":"Variable","name":{"kind":"Name","value":"ids"}}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<RecipesByIdsQuery, RecipesByIdsQueryVariables>;
export const MyRecipesDocument = {"kind":"Document","definitions":[{"kind":"OperationDefinition","operation":"query","name":{"kind":"Name","value":"MyRecipes"},"variableDefinitions":[{"kind":"VariableDefinition","variable":{"kind":"Variable","name":{"kind":"Name","value":"userId"}},"type":{"kind":"NonNullType","type":{"kind":"NamedType","name":{"kind":"Name","value":"String"}}}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"recipes"},"arguments":[{"kind":"Argument","name":{"kind":"Name","value":"where"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"user_id"},"value":{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"_eq"},"value":{"kind":"Variable","name":{"kind":"Name","value":"userId"}}}]}}]}},{"kind":"Argument","name":{"kind":"Name","value":"order_by"},"value":{"kind":"ListValue","values":[{"kind":"ObjectValue","fields":[{"kind":"ObjectField","name":{"kind":"Name","value":"created_at"},"value":{"kind":"EnumValue","value":"desc"}}]}]}}],"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"FragmentSpread","name":{"kind":"Name","value":"RecipeSummaryFields"}}]}}]}},{"kind":"FragmentDefinition","name":{"kind":"Name","value":"RecipeSummaryFields"},"typeCondition":{"kind":"NamedType","name":{"kind":"Name","value":"recipes"}},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"user_id"}},{"kind":"Field","name":{"kind":"Name","value":"title"}},{"kind":"Field","name":{"kind":"Name","value":"description"}},{"kind":"Field","name":{"kind":"Name","value":"prep_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"cook_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"total_minutes"}},{"kind":"Field","name":{"kind":"Name","value":"servings"}},{"kind":"Field","name":{"kind":"Name","value":"calories"}},{"kind":"Field","name":{"kind":"Name","value":"difficulty"}},{"kind":"Field","name":{"kind":"Name","value":"price"}},{"kind":"Field","name":{"kind":"Name","value":"rating_average"}},{"kind":"Field","name":{"kind":"Name","value":"rating_count"}},{"kind":"Field","name":{"kind":"Name","value":"recipe_images"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"id"}},{"kind":"Field","name":{"kind":"Name","value":"image_url"}},{"kind":"Field","name":{"kind":"Name","value":"is_featured"}}]}},{"kind":"Field","name":{"kind":"Name","value":"recipe_tags"},"selectionSet":{"kind":"SelectionSet","selections":[{"kind":"Field","name":{"kind":"Name","value":"tag"}}]}}]}}]} as unknown as DocumentNode<MyRecipesQuery, MyRecipesQueryVariables>;