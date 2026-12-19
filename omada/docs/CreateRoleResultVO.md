# CreateRoleResultVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique identifier of the created role. | [optional] 
**RoleId** | Pointer to **string** | Role ID. This field will be removed in a future release; use id instead. | [optional] 

## Methods

### NewCreateRoleResultVO

`func NewCreateRoleResultVO() *CreateRoleResultVO`

NewCreateRoleResultVO instantiates a new CreateRoleResultVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateRoleResultVOWithDefaults

`func NewCreateRoleResultVOWithDefaults() *CreateRoleResultVO`

NewCreateRoleResultVOWithDefaults instantiates a new CreateRoleResultVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreateRoleResultVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreateRoleResultVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreateRoleResultVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CreateRoleResultVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRoleId

`func (o *CreateRoleResultVO) GetRoleId() string`

GetRoleId returns the RoleId field if non-nil, zero value otherwise.

### GetRoleIdOk

`func (o *CreateRoleResultVO) GetRoleIdOk() (*string, bool)`

GetRoleIdOk returns a tuple with the RoleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleId

`func (o *CreateRoleResultVO) SetRoleId(v string)`

SetRoleId sets RoleId field to given value.

### HasRoleId

`func (o *CreateRoleResultVO) HasRoleId() bool`

HasRoleId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


