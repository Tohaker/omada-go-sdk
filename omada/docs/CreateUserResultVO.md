# CreateUserResultVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique identifier of the created user. | [optional] 
**UserId** | Pointer to **string** | User ID. This field will be removed in a future release; use id instead. | [optional] 

## Methods

### NewCreateUserResultVO

`func NewCreateUserResultVO() *CreateUserResultVO`

NewCreateUserResultVO instantiates a new CreateUserResultVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateUserResultVOWithDefaults

`func NewCreateUserResultVOWithDefaults() *CreateUserResultVO`

NewCreateUserResultVOWithDefaults instantiates a new CreateUserResultVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreateUserResultVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreateUserResultVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreateUserResultVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CreateUserResultVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetUserId

`func (o *CreateUserResultVO) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *CreateUserResultVO) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *CreateUserResultVO) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *CreateUserResultVO) HasUserId() bool`

HasUserId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


