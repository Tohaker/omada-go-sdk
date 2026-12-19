# Certificate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CerId** | **string** | Certificate ID, kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead. | 
**CerName** | Pointer to **string** | Certificate name | [optional] 
**CerType** | Pointer to **string** | Certificate type | [optional] 
**Enable** | Pointer to **bool** | Certificate enable status | [optional] 
**Id** | Pointer to **string** | Certificate ID, unified primary ID | [optional] 
**KeyId** | Pointer to **string** | Certificate key ID | [optional] 
**KeyName** | Pointer to **string** | Certificate key name | [optional] 
**KeyPassword** | Pointer to **string** | Certificate key password | [optional] 
**TrustPassword** | Pointer to **string** | Certificate trust password | [optional] 

## Methods

### NewCertificate

`func NewCertificate(cerId string, ) *Certificate`

NewCertificate instantiates a new Certificate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCertificateWithDefaults

`func NewCertificateWithDefaults() *Certificate`

NewCertificateWithDefaults instantiates a new Certificate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCerId

`func (o *Certificate) GetCerId() string`

GetCerId returns the CerId field if non-nil, zero value otherwise.

### GetCerIdOk

`func (o *Certificate) GetCerIdOk() (*string, bool)`

GetCerIdOk returns a tuple with the CerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCerId

`func (o *Certificate) SetCerId(v string)`

SetCerId sets CerId field to given value.


### GetCerName

`func (o *Certificate) GetCerName() string`

GetCerName returns the CerName field if non-nil, zero value otherwise.

### GetCerNameOk

`func (o *Certificate) GetCerNameOk() (*string, bool)`

GetCerNameOk returns a tuple with the CerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCerName

`func (o *Certificate) SetCerName(v string)`

SetCerName sets CerName field to given value.

### HasCerName

`func (o *Certificate) HasCerName() bool`

HasCerName returns a boolean if a field has been set.

### GetCerType

`func (o *Certificate) GetCerType() string`

GetCerType returns the CerType field if non-nil, zero value otherwise.

### GetCerTypeOk

`func (o *Certificate) GetCerTypeOk() (*string, bool)`

GetCerTypeOk returns a tuple with the CerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCerType

`func (o *Certificate) SetCerType(v string)`

SetCerType sets CerType field to given value.

### HasCerType

`func (o *Certificate) HasCerType() bool`

HasCerType returns a boolean if a field has been set.

### GetEnable

`func (o *Certificate) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *Certificate) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *Certificate) SetEnable(v bool)`

SetEnable sets Enable field to given value.

### HasEnable

`func (o *Certificate) HasEnable() bool`

HasEnable returns a boolean if a field has been set.

### GetId

`func (o *Certificate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Certificate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Certificate) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Certificate) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKeyId

`func (o *Certificate) GetKeyId() string`

GetKeyId returns the KeyId field if non-nil, zero value otherwise.

### GetKeyIdOk

`func (o *Certificate) GetKeyIdOk() (*string, bool)`

GetKeyIdOk returns a tuple with the KeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyId

`func (o *Certificate) SetKeyId(v string)`

SetKeyId sets KeyId field to given value.

### HasKeyId

`func (o *Certificate) HasKeyId() bool`

HasKeyId returns a boolean if a field has been set.

### GetKeyName

`func (o *Certificate) GetKeyName() string`

GetKeyName returns the KeyName field if non-nil, zero value otherwise.

### GetKeyNameOk

`func (o *Certificate) GetKeyNameOk() (*string, bool)`

GetKeyNameOk returns a tuple with the KeyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyName

`func (o *Certificate) SetKeyName(v string)`

SetKeyName sets KeyName field to given value.

### HasKeyName

`func (o *Certificate) HasKeyName() bool`

HasKeyName returns a boolean if a field has been set.

### GetKeyPassword

`func (o *Certificate) GetKeyPassword() string`

GetKeyPassword returns the KeyPassword field if non-nil, zero value otherwise.

### GetKeyPasswordOk

`func (o *Certificate) GetKeyPasswordOk() (*string, bool)`

GetKeyPasswordOk returns a tuple with the KeyPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPassword

`func (o *Certificate) SetKeyPassword(v string)`

SetKeyPassword sets KeyPassword field to given value.

### HasKeyPassword

`func (o *Certificate) HasKeyPassword() bool`

HasKeyPassword returns a boolean if a field has been set.

### GetTrustPassword

`func (o *Certificate) GetTrustPassword() string`

GetTrustPassword returns the TrustPassword field if non-nil, zero value otherwise.

### GetTrustPasswordOk

`func (o *Certificate) GetTrustPasswordOk() (*string, bool)`

GetTrustPasswordOk returns a tuple with the TrustPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrustPassword

`func (o *Certificate) SetTrustPassword(v string)`

SetTrustPassword sets TrustPassword field to given value.

### HasTrustPassword

`func (o *Certificate) HasTrustPassword() bool`

HasTrustPassword returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


